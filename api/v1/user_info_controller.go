package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/pkg/rpcapi"
)

func Register(c *gin.Context) {
	accountRPC(c, &rpcapi.RegisterRequest{}, businessRPC.User().Register, "Register", loginSuccess)
}

func Login(c *gin.Context) {
	accountRPC(c, &rpcapi.LoginRequest{}, businessRPC.User().Login, "Login", loginSuccess)
}

func SmsLogin(c *gin.Context) {
	accountRPC(c, &rpcapi.SmsLoginRequest{}, businessRPC.User().SmsLogin, "SmsLogin", loginSuccess)
}

func ResetPassword(c *gin.Context) {
	accountRPC(c, &rpcapi.ResetPasswordRequest{}, businessRPC.User().ResetPassword, "ResetPassword", passwordResetSuccess)
}

func UpdateUserInfo(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.UpdateUserInfoRequest{}, businessRPC.User().UpdateUserInfo)
}

func GetUserInfoList(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.GetUserInfoListRequest{}, businessRPC.User().GetUserInfoList)
}

func AbleUsers(c *gin.Context) {
	changeAccounts(c, businessRPC.User().AbleUsers)
}

func DisableUsers(c *gin.Context) {
	changeAccounts(c, businessRPC.User().DisableUsers)
}

func GetUserInfo(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.GetUserInfoRequest{}, businessRPC.User().GetUserInfo)
}

func DeleteUsers(c *gin.Context) {
	changeAccounts(c, businessRPC.User().DeleteUsers)
}

func SetAdmin(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.AbleUsersRequest{}, businessRPC.User().SetAdmin)
}

func SendSmsCode(c *gin.Context) {
	accountRPC(c, &rpcapi.SendSmsCodeRequest{}, businessRPC.User().SendSmsCode, "SendSmsCode", nil)
}
