package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/pkg/rpcapi"
)

func GetCurContactListInChatRoom(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "GetCurContactListInChatRoom", &request.GetCurContactListInChatRoomRequest{})
}
