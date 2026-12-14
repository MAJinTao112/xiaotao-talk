package v1

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"xiaotao-talk/internal/auth"
	myredis "xiaotao-talk/internal/service/redis"
	"xiaotao-talk/pkg/rpcapi"
)

const (
	claimsKey = "auth-claims"
)

var loginSessions *auth.Manager

func ConfigureAuth(key []byte) *auth.Manager {
	loginSessions = auth.NewManager(key, myredis.Sessions{}, auth.SessionTTL)
	return loginSessions
}

func OriginAllowed(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}
	if origin == "https://"+r.Host {
		return true
	}
	for _, allowed := range strings.Split(os.Getenv("XIAOTAO_TALK_ALLOWED_ORIGINS"), ",") {
		if origin == strings.TrimSpace(allowed) {
			return true
		}
	}
	return false
}

func CheckRequestOrigin(c *gin.Context) {
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
		if c.GetHeader("Sec-Fetch-Site") == "cross-site" ||
			c.GetHeader("Origin") != "" && !OriginAllowed(c.Request) {
			authError(c, http.StatusForbidden)
			return
		}
	}
	c.Next()
}

func RequireAuth(c *gin.Context) {
	raw, err := c.Cookie(auth.CookieName)
	if err != nil || loginSessions == nil {
		authError(c, http.StatusUnauthorized)
		return
	}
	claims, err := loginSessions.Verify(c.Request.Context(), raw)
	if err != nil {
		if errors.Is(err, auth.ErrUnauthorized) {
			authError(c, http.StatusUnauthorized)
		} else {
			authError(c, http.StatusServiceUnavailable)
		}
		return
	}
	c.Set(claimsKey, claims)
	c.Next()
}

func CurrentClaims(c *gin.Context) *auth.Claims {
	return c.MustGet(claimsKey).(*auth.Claims)
}

func authError(c *gin.Context, status int) {
	message := map[int]string{
		http.StatusUnauthorized:       "登录已失效，请重新登录",
		http.StatusForbidden:          "没有操作权限",
		http.StatusTooManyRequests:    "操作过于频繁，请稍后再试",
		http.StatusServiceUnavailable: "认证服务暂不可用，请稍后再试",
	}[status]
	c.AbortWithStatusJSON(status, gin.H{"code": status, "message": message})
}

func AuthError(c *gin.Context, status int) { authError(c, status) }

func setSessionCookie(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: auth.CookieName, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

func startLogin(c *gin.Context, data json.RawMessage) bool {
	var profile struct {
		UserID string `json:"uuid"`
	}
	if json.Unmarshal(data, &profile) != nil || profile.UserID == "" {
		authError(c, http.StatusServiceUnavailable)
		return false
	}
	session, err := businessRPC.User().IssueLogin(c.Request.Context(), &rpcapi.UserID{UserId: profile.UserID})
	if err != nil {
		authError(c, http.StatusServiceUnavailable)
		return false
	}
	closeChatSessions(c, &rpcapi.CloseSessionsRequest{
		UserIds: []string{profile.UserID}, SessionId: session.SessionId, KeepCurrent: true,
	})
	setSessionCookie(c, session.Token, int(time.Until(time.Unix(session.ExpiresAt, 0)).Seconds()))
	c.Header("Cache-Control", "no-store")
	return true
}

func Logout(c *gin.Context) {
	claims := CurrentClaims(c)
	if _, err := businessRPC.User().RevokeLogin(c.Request.Context(), &rpcapi.RevokeLoginRequest{
		UserId: claims.Subject, SessionId: claims.ID,
	}); err != nil {
		authError(c, http.StatusServiceUnavailable)
		return
	}
	closeChatSessions(c, &rpcapi.CloseSessionsRequest{
		UserIds: []string{claims.Subject}, SessionId: claims.ID,
	})
	setSessionCookie(c, "", -1)
	JsonBack(c, "已退出登录", 0, nil)
}

func allowAccountAttempt(c *gin.Context, operation, telephone string) bool {
	limit := 10
	if operation == "SendSmsCode" {
		limit = 4
	}
	// Bounds and namespaces are independent; varying a phone number cannot
	// bypass the IP bucket, and varying IPs cannot bypass the account bucket.
	keys := []struct {
		name  string
		limit int
	}{
		{"ip:" + c.ClientIP(), limit * 5},
		{fmt.Sprintf("account:%x", sha256.Sum256([]byte(telephone))), limit},
	}
	for _, key := range keys {
		ok, err := myredis.Attempt(c.Request.Context(), operation+":"+key.name, key.limit, 5*time.Minute)
		if err != nil {
			authError(c, http.StatusServiceUnavailable)
			return false
		}
		if !ok {
			authError(c, http.StatusTooManyRequests)
			return false
		}
	}
	return true
}
