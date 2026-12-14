package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/pkg/rpcapi"
)

func OpenSession(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.OpenSessionRequest{}, businessRPC.Session().OpenSession)
}

func GetUserSessionList(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.OwnlistRequest{}, businessRPC.Session().GetUserSessionList)
}

func GetGroupSessionList(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.OwnlistRequest{}, businessRPC.Session().GetGroupSessionList)
}

func DeleteSession(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.DeleteSessionRequest{}, businessRPC.Session().DeleteSession)
}

func CheckOpenSessionAllowed(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.CreateSessionRequest{}, businessRPC.Session().CheckOpenSessionAllowed)
}

func MarkSessionRead(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.MarkReadRequest{}, businessRPC.Session().MarkRead)
}
