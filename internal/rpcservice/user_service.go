package rpcservice

import (
	"xiaotao-talk/internal/dto/request"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

type UserService struct{}

func (s *UserService) Call(req *rpcapi.Request, reply *rpcapi.Reply) error {
	switch req.Operation {
	case "Register":
		input, err := decode[request.RegisterRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.UserInfoService.Register(input)
		return set(reply, message, code, data)
	case "Login":
		input, err := decode[request.LoginRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.UserInfoService.Login(input)
		return set(reply, message, code, data)
	case "SmsLogin":
		input, err := decode[request.SmsLoginRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.UserInfoService.SmsLogin(input)
		return set(reply, message, code, data)
	case "ResetPassword":
		input, err := decode[request.ResetPasswordRequest](req)
		if err != nil {
			return err
		}
		message, userID, code := gormservice.UserInfoService.ResetPassword(input)
		return set(reply, message, code, userID)
	case "UpdateUserInfo":
		input, err := decode[request.UpdateUserInfoRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserInfoService.UpdateUserInfo(input)
		return set(reply, message, code, nil)
	case "GetUserInfoList":
		input, err := decode[request.GetUserInfoListRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.UserInfoService.GetUserInfoList(input.OwnerId)
		return set(reply, message, code, data)
	case "AbleUsers":
		input, err := decode[request.AbleUsersRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserInfoService.AbleUsers(input.UuidList)
		return set(reply, message, code, nil)
	case "DisableUsers":
		input, err := decode[request.AbleUsersRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserInfoService.DisableUsers(input.UuidList)
		return set(reply, message, code, nil)
	case "GetUserInfo":
		input, err := decode[request.GetUserInfoRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.UserInfoService.GetUserInfo(input.Uuid)
		return set(reply, message, code, data)
	case "DeleteUsers":
		input, err := decode[request.AbleUsersRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserInfoService.DeleteUsers(input.UuidList)
		return set(reply, message, code, nil)
	case "SetAdmin":
		input, err := decode[request.AbleUsersRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserInfoService.SetAdmin(input.UuidList, input.IsAdmin)
		return set(reply, message, code, nil)
	case "SendSmsCode":
		input, err := decode[request.SendSmsCodeRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserInfoService.SendSmsCode(input.Telephone)
		return set(reply, message, code, nil)
	default:
		return unsupported(rpcapi.UserService, req.Operation)
	}
}
