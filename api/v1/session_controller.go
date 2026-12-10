package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/pkg/rpcapi"
)

func OpenSession(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.SessionService, "OpenSession", &request.OpenSessionRequest{})
}

func GetUserSessionList(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.SessionService, "GetUserSessionList", &request.OwnlistRequest{})
}

func GetGroupSessionList(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.SessionService, "GetGroupSessionList", &request.OwnlistRequest{})
}

func DeleteSession(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.SessionService, "DeleteSession", &request.DeleteSessionRequest{})
}

func CheckOpenSessionAllowed(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.SessionService, "CheckOpenSessionAllowed", &request.CreateSessionRequest{})
}

func MarkSessionRead(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.SessionService, "MarkRead", &request.MarkReadRequest{})
}
