package https_server

import (
	"os"
	"strings"

	v1 "xiaotao-talk/api/v1"
	"xiaotao-talk/internal/config"
	"xiaotao-talk/pkg/ssl"

	"github.com/gin-gonic/gin"
)

var GE *gin.Engine

func init() {
	GE = gin.Default()
	var proxies []string
	for _, proxy := range strings.Split(os.Getenv("XIAOTAO_TALK_TRUSTED_PROXIES"), ",") {
		if proxy = strings.TrimSpace(proxy); proxy != "" {
			proxies = append(proxies, proxy)
		}
	}
	if err := GE.SetTrustedProxies(proxies); err != nil {
		panic("invalid XIAOTAO_TALK_TRUSTED_PROXIES")
	}
	GE.Use(v1.CheckRequestOrigin)
	GE.Use(ssl.TlsHandler(config.GetConfig().MainConfig.Host, config.GetConfig().MainConfig.Port))
	conf := config.GetConfig().RPCConfig
	chat := proxyTo(conf.Endpoint("chat").HTTPURL)
	moment := proxyTo(conf.Endpoint("moment").HTTPURL)
	for _, method := range []string{"GET", "HEAD"} {
		GE.Handle(method, "/static/avatars/*asset", chat)
		GE.Handle(method, "/static/files/*asset", chat)
	}
	GE.GET("/wss", chat)
	GE.POST("/message/uploadAvatar", chat)
	GE.POST("/message/uploadFile", chat)
	GE.POST("/message/uploadImage", chat)
	GE.GET("/message/image/:imageKey", chat)
	GE.POST("/moment/uploadImage", moment)
	GE.GET("/moment/image/:mediaKey", moment)
	GE.POST("/login", v1.Login)
	GE.POST("/register", v1.Register)
	GE.POST("/user/sendSmsCode", v1.SendSmsCode)
	GE.POST("/user/smsLogin", v1.SmsLogin)
	GE.POST("/user/resetPassword", v1.ResetPassword)

	protected := GE.Group("", v1.RequireAuth)
	protected.POST("/user/updateUserInfo", v1.UpdateUserInfo)
	protected.POST("/user/getUserInfoList", v1.GetUserInfoList)
	protected.POST("/user/ableUsers", v1.AbleUsers)
	protected.POST("/user/getUserInfo", v1.GetUserInfo)
	protected.POST("/user/disableUsers", v1.DisableUsers)
	protected.POST("/user/deleteUsers", v1.DeleteUsers)
	protected.POST("/user/setAdmin", v1.SetAdmin)
	protected.POST("/user/wsLogout", v1.Logout)
	protected.POST("/group/createGroup", v1.CreateGroup)
	protected.POST("/group/loadMyGroup", v1.LoadMyGroup)
	protected.POST("/group/checkGroupAddMode", v1.CheckGroupAddMode)
	protected.POST("/group/enterGroupDirectly", v1.EnterGroupDirectly)
	protected.POST("/group/leaveGroup", v1.LeaveGroup)
	protected.POST("/group/dismissGroup", v1.DismissGroup)
	protected.POST("/group/getGroupInfo", v1.GetGroupInfo)
	protected.POST("/group/getGroupInfoList", v1.GetGroupInfoList)
	protected.POST("/group/deleteGroups", v1.DeleteGroups)
	protected.POST("/group/setGroupsStatus", v1.SetGroupsStatus)
	protected.POST("/group/updateGroupInfo", v1.UpdateGroupInfo)
	protected.POST("/group/getGroupMemberList", v1.GetGroupMemberList)
	protected.POST("/group/removeGroupMembers", v1.RemoveGroupMembers)
	protected.POST("/session/openSession", v1.OpenSession)
	protected.POST("/session/getUserSessionList", v1.GetUserSessionList)
	protected.POST("/session/getGroupSessionList", v1.GetGroupSessionList)
	protected.POST("/session/deleteSession", v1.DeleteSession)
	protected.POST("/session/checkOpenSessionAllowed", v1.CheckOpenSessionAllowed)
	protected.POST("/session/markRead", v1.MarkSessionRead)
	protected.POST("/contact/getUserList", v1.GetUserList)
	protected.POST("/contact/loadMyJoinedGroup", v1.LoadMyJoinedGroup)
	protected.POST("/contact/getContactInfo", v1.GetContactInfo)
	protected.POST("/contact/deleteContact", v1.DeleteContact)
	protected.POST("/contact/applyContact", v1.ApplyContact)
	protected.POST("/contact/getNewContactList", v1.GetNewContactList)
	protected.POST("/contact/passContactApply", v1.PassContactApply)
	protected.POST("/contact/blackContact", v1.BlackContact)
	protected.POST("/contact/cancelBlackContact", v1.CancelBlackContact)
	protected.POST("/contact/getAddGroupList", v1.GetAddGroupList)
	protected.POST("/contact/refuseContactApply", v1.RefuseContactApply)
	protected.POST("/contact/blackApply", v1.BlackApply)
	protected.POST("/message/getMessageList", v1.GetMessageList)
	protected.POST("/message/getGroupMessageList", v1.GetGroupMessageList)
	protected.POST("/message/browse", v1.BrowseMessages)
	protected.POST("/message/recall", v1.RecallMessage)
	protected.POST("/moment/create", v1.CreateMoment)
	protected.POST("/moment/list", v1.ListMoments)
	protected.POST("/moment/detail", v1.GetMomentDetail)
	protected.POST("/moment/like", v1.ToggleMomentLike)
	protected.POST("/moment/comment", v1.CommentMoment)
	protected.POST("/moment/delete", v1.DeleteMoment)
	protected.POST("/moment/notifications", v1.ListMomentNotifications)
	protected.POST("/moment/notifications/read", v1.ReadMomentNotifications)
	protected.POST("/chatroom/getCurContactListInChatRoom", v1.GetCurContactListInChatRoom)

}
