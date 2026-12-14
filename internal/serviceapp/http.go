package serviceapp

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	v1 "xiaotao-talk/api/v1"
	"xiaotao-talk/internal/access"
	"xiaotao-talk/internal/auth"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/internal/rpcservice"
	"xiaotao-talk/internal/service/chat"
	"xiaotao-talk/internal/service/gorm"
)

func httpRoutes(role string, sessions *auth.Manager, lookup rpcservice.ActorLookup) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), v1.CheckRequestOrigin)
	if role == "chat" {
		r.Static("/static/avatars", config.GetConfig().StaticAvatarPath)
	}
	if lookup == nil {
		lookup = access.User
	}
	protected := r.Group("", v1.RequireAuth, func(c *gin.Context) { requireActiveUser(c, lookup) })
	switch role {
	case "chat":
		protected.Static("/static/files", config.GetConfig().StaticFilePath)
		protected.POST("/message/uploadAvatar", UploadAvatar)
		protected.POST("/message/uploadFile", UploadFile)
		protected.POST("/message/uploadImage", UploadImage)
		protected.GET("/message/image/:imageKey", GetChatImage)
		protected.GET("/wss", func(c *gin.Context) {
			if !v1.OriginAllowed(c.Request) {
				v1.AuthError(c, http.StatusForbidden)
				return
			}
			chat.NewClientInit(c, v1.CurrentClaims(c), sessions)
		})
	case "moment":
		protected.POST("/moment/uploadImage", UploadMomentImage)
		protected.GET("/moment/image/:mediaKey", GetMomentImage)
	}
	return r
}

func requireActiveUser(c *gin.Context, lookup rpcservice.ActorLookup) {
	if _, err := lookup(c.Request.Context(), v1.CurrentClaims(c).Subject); err != nil {
		if errors.Is(err, access.ErrForbidden) {
			v1.AuthError(c, http.StatusUnauthorized)
		} else {
			v1.AuthError(c, http.StatusServiceUnavailable)
		}
		return
	}
	c.Next()
}

// UploadAvatar 上传头像
func UploadAvatar(c *gin.Context) {
	message, ret := gorm.MessageService.UploadAvatar(c)
	v1.JsonBack(c, message, ret, nil)
}

// UploadFile 上传文件
func UploadFile(c *gin.Context) {
	message, ret := gorm.MessageService.UploadFile(c)
	v1.JsonBack(c, message, ret, nil)
}

// UploadImage 上传会话图片（校验会话权限、图片真实格式和大小）
func UploadImage(c *gin.Context) {
	actor := v1.CurrentClaims(c)
	receiveID := strings.TrimSpace(c.PostForm("receive_id"))
	if receiveID == "" {
		v1.JsonBack(c, "缺少会话接收方 receive_id", -2, nil)
		return
	}
	if err := access.Conversation(c.Request.Context(), actor.Subject, receiveID); err != nil {
		if errors.Is(err, access.ErrForbidden) {
			v1.AuthError(c, http.StatusForbidden)
		} else {
			v1.AuthError(c, http.StatusServiceUnavailable)
		}
		return
	}
	message, data, ret := gorm.MessageService.UploadChatImage(c, actor.Subject, receiveID)
	v1.JsonBack(c, message, ret, data)
}

// GetChatImage 按会话权限与撤回状态访问聊天图片
func GetChatImage(c *gin.Context) {
	actor := v1.CurrentClaims(c)
	gorm.MessageService.ServeChatImage(c, actor.Subject, c.Param("imageKey"))
}

// UploadMomentImage 上传动态图片（校验真实图片格式与 10MB 大小限制）
func UploadMomentImage(c *gin.Context) {
	actor := v1.CurrentClaims(c)
	message, data, ret := gorm.MomentService.UploadMomentImage(c, actor.Subject)
	v1.JsonBack(c, message, ret, data)
}

// GetMomentImage 按动态可见性与删除状态访问动态图片
func GetMomentImage(c *gin.Context) {
	actor := v1.CurrentClaims(c)
	gorm.MomentService.ServeMomentImage(c, actor.Subject, c.Param("mediaKey"))
}
