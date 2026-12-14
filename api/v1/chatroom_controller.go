package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/pkg/rpcapi"
)

func GetCurContactListInChatRoom(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.GetCurContactListInChatRoomRequest{}, businessRPC.Contact().GetCurContactListInChatRoom)
}
