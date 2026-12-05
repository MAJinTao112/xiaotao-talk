package v1

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"xiaotao-talk/internal/access"
	"xiaotao-talk/internal/auth"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/internal/service/chat"
	myredis "xiaotao-talk/internal/service/redis"
)

const (
	claimsKey = "auth-claims"
	actorKey  = "auth-actor"
)

var loginSessions *auth.Manager

func ConfigureAuth(key []byte) {
	loginSessions = auth.NewManager(key, myredis.Sessions{}, 30*time.Minute)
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
	actor, err := access.User(c.Request.Context(), claims.Subject)
	if errors.Is(err, access.ErrForbidden) {
		authError(c, http.StatusUnauthorized)
		return
	}
	if err != nil {
		authError(c, http.StatusServiceUnavailable)
		return
	}
	c.Set(claimsKey, claims)
	c.Set(actorKey, actor)
	c.Next()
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

func setSessionCookie(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: auth.CookieName, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

func startLogin(c *gin.Context, data any) bool {
	profile, _ := data.(map[string]any)
	userID, _ := profile["uuid"].(string)
	if userID == "" || loginSessions == nil {
		authError(c, http.StatusServiceUnavailable)
		return false
	}
	token, claims, err := loginSessions.Issue(c.Request.Context(), userID)
	if err != nil {
		authError(c, http.StatusServiceUnavailable)
		return false
	}
	chat.CloseOtherSession(userID, claims.ID)
	setSessionCookie(c, token, int(time.Until(claims.ExpiresAt.Time).Seconds()))
	c.Header("Cache-Control", "no-store")
	return true
}

func Logout(c *gin.Context) {
	claims := c.MustGet(claimsKey).(*auth.Claims)
	if err := loginSessions.Revoke(c.Request.Context(), claims); err != nil {
		authError(c, http.StatusServiceUnavailable)
		return
	}
	chat.CloseSession(claims.Subject, claims.ID)
	setSessionCookie(c, "", -1)
	JsonBack(c, "已退出登录", 0, nil)
}

func currentActor(c *gin.Context) model.UserInfo {
	return c.MustGet(actorKey).(model.UserInfo)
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
