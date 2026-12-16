package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/pkg/rpcapi"
)

func GetMessageList(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.GetMessageListRequest{}, businessRPC.Message().GetMessageList)
}

func GetGroupMessageList(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.GetGroupMessageListRequest{}, businessRPC.Message().GetGroupMessageList)
}

func BrowseMessages(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.BrowseMessagesRequest{}, businessRPC.Message().BrowseMessages)
}

func RecallMessage(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.RecallMessageRequest{}, businessRPC.Message().RecallMessage)
}
