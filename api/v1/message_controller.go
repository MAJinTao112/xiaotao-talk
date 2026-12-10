package v1

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"xiaotao-talk/internal/access"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/rpcclient"
	"xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/rpcapi"
	"xiaotao-talk/pkg/zlog"
)

// GetMessageList 获取聊天记录
func GetMessageList(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.MessageService, "GetMessageList", &request.GetMessageListRequest{})
}

// GetGroupMessageList 获取群聊消息记录
func GetGroupMessageList(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.MessageService, "GetGroupMessageList", &request.GetGroupMessageListRequest{})
}

// RecallMessage 撤回 3 分钟内的本人文本或图片消息
func RecallMessage(c *gin.Context) {
	body := &request.RecallMessageRequest{}
	if c.ShouldBindJSON(body) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请求格式错误"})
		return
	}
	actor := currentActor(c)
	if err := authorizeBody(c.Request.Context(), actor, body); err != nil {
		if errors.Is(err, access.ErrForbidden) {
			authError(c, http.StatusForbidden)
		} else {
			authError(c, http.StatusServiceUnavailable)
		}
		return
	}
	message, code, data, err := rpcclient.Call(c.Request.Context(), rpcapi.MessageService, "RecallMessage", body)
	if err != nil {
		zlog.Error("MessageService.RecallMessage RPC failed: " + err.Error())
		JsonBack(c, constants.SYSTEM_ERROR, -1, nil)
		return
	}
	JsonBack(c, message, code, data)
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

// UploadImage 上传会话图片（校验会话权限、图片真实格式和大小）
func UploadImage(c *gin.Context) {
	actor := currentActor(c)
	receiveID := strings.TrimSpace(c.PostForm("receive_id"))
	if receiveID == "" {
		JsonBack(c, "缺少会话接收方 receive_id", -2, nil)
		return
	}
	if err := access.Conversation(c.Request.Context(), actor.Uuid, receiveID); err != nil {
		if errors.Is(err, access.ErrForbidden) {
			authError(c, http.StatusForbidden)
		} else {
			authError(c, http.StatusServiceUnavailable)
		}
		return
	}
	message, data, ret := gorm.MessageService.UploadChatImage(c, actor.Uuid, receiveID)
	JsonBack(c, message, ret, data)
}

// GetChatImage 按会话权限与撤回状态访问聊天图片
func GetChatImage(c *gin.Context) {
	actor := currentActor(c)
	gorm.MessageService.ServeChatImage(c, actor.Uuid, c.Param("imageKey"))
}
