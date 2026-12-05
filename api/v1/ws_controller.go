package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xiaotao-talk/internal/auth"
	"xiaotao-talk/internal/service/chat"
)

func WsLogin(c *gin.Context) {
	if !OriginAllowed(c.Request) {
		authError(c, http.StatusForbidden)
		return
	}
	claims := c.MustGet(claimsKey).(*auth.Claims)
	chat.NewClientInit(c, claims, loginSessions)
}
