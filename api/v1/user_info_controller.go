package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/pkg/rpcapi"
)

func Register(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.UserService, "Register", &request.RegisterRequest{})
}

func Login(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.UserService, "Login", &request.LoginRequest{})
}

func SmsLogin(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.UserService, "SmsLogin", &request.SmsLoginRequest{})
}

func ResetPassword(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.UserService, "ResetPassword", &request.ResetPasswordRequest{})
}

func UpdateUserInfo(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.UserService, "UpdateUserInfo", &request.UpdateUserInfoRequest{})
}

func GetUserInfoList(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.UserService, "GetUserInfoList", &request.GetUserInfoListRequest{})
}

func AbleUsers(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.UserService, "AbleUsers", &request.AbleUsersRequest{})
}

func DisableUsers(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.UserService, "DisableUsers", &request.AbleUsersRequest{})
}

func GetUserInfo(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.UserService, "GetUserInfo", &request.GetUserInfoRequest{})
}

func DeleteUsers(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.UserService, "DeleteUsers", &request.AbleUsersRequest{})
}

func SetAdmin(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.UserService, "SetAdmin", &request.AbleUsersRequest{})
}

func SendSmsCode(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.UserService, "SendSmsCode", &request.SendSmsCodeRequest{})
}
