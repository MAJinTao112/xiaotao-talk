package v1

import (
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"

	"github.com/gin-gonic/gin"
)

// GetMessageList 获取聊天记录
func GetMessageList(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.MessageService, "GetMessageList", &request.GetMessageListRequest{})
}

// GetGroupMessageList 获取群聊消息记录
func GetGroupMessageList(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.MessageService, "GetGroupMessageList", &request.GetGroupMessageListRequest{})
}

// UploadAvatar 上传头像
func UploadAvatar(c *gin.Context) {
	message, ret := gorm.MessageService.UploadAvatar(c)
	JsonBack(c, message, ret, nil)
}

// UploadFile 上传文件
func UploadFile(c *gin.Context) {
	message, ret := gorm.MessageService.UploadFile(c)
	JsonBack(c, message, ret, nil)
}
