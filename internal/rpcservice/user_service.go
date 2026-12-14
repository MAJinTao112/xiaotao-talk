package rpcservice

import (
	"context"

	"xiaotao-talk/internal/auth"
	"xiaotao-talk/internal/dto/request"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

type UserService struct {
	rpcapi.UnimplementedUserServiceServer
	Sessions *auth.Manager
}

func (s *UserService) Register(ctx context.Context, req *rpcapi.RegisterRequest) (*rpcapi.Reply, error) {
	input := request.RegisterRequest{
		Telephone: req.GetTelephone(),
		Password:  req.GetPassword(),
		Nickname:  req.GetNickname(),
		SmsCode:   req.GetSmsCode(),
	}
	message, data, code := gormservice.UserInfoService.Register(input)
	return reply(message, code, data)
}

func (s *UserService) Login(ctx context.Context, req *rpcapi.LoginRequest) (*rpcapi.Reply, error) {
	input := request.LoginRequest{
		Telephone: req.GetTelephone(),
		Password:  req.GetPassword(),
	}
	message, data, code := gormservice.UserInfoService.Login(input)
	return reply(message, code, data)
}

func (s *UserService) SmsLogin(ctx context.Context, req *rpcapi.SmsLoginRequest) (*rpcapi.Reply, error) {
	input := request.SmsLoginRequest{
		Telephone: req.GetTelephone(),
		SmsCode:   req.GetSmsCode(),
	}
	message, data, code := gormservice.UserInfoService.SmsLogin(input)
	return reply(message, code, data)
}

func (s *UserService) ResetPassword(ctx context.Context, req *rpcapi.ResetPasswordRequest) (*rpcapi.Reply, error) {
	input := request.ResetPasswordRequest{
		Telephone: req.GetTelephone(),
		SmsCode:   req.GetSmsCode(),
		Password:  req.GetPassword(),
	}
	message, userID, code := gormservice.UserInfoService.ResetPassword(input)
	return reply(message, code, userID)
}

func (s *UserService) UpdateUserInfo(ctx context.Context, req *rpcapi.UpdateUserInfoRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	input := request.UpdateUserInfoRequest{
		Uuid:      req.GetUuid(),
		Email:     req.GetEmail(),
		Nickname:  req.GetNickname(),
		Birthday:  req.GetBirthday(),
		Signature: req.GetSignature(),
		Avatar:    req.GetAvatar(),
	}
	message, code := gormservice.UserInfoService.UpdateUserInfo(input)
	return reply(message, code, nil)
}

func (s *UserService) GetUserInfoList(ctx context.Context, req *rpcapi.GetUserInfoListRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.UserInfoService.GetUserInfoList(req.GetOwnerId())
	return reply(message, code, data)
}

func (s *UserService) AbleUsers(ctx context.Context, req *rpcapi.AbleUsersRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.UserInfoService.AbleUsers(req.GetUuidList())
	return reply(message, code, nil)
}

func (s *UserService) DisableUsers(ctx context.Context, req *rpcapi.AbleUsersRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.UserInfoService.DisableUsers(req.GetUuidList())
	return reply(message, code, nil)
}

func (s *UserService) GetUserInfo(ctx context.Context, req *rpcapi.GetUserInfoRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.UserInfoService.GetUserInfo(req.GetUuid())
	return reply(message, code, data)
}

func (s *UserService) DeleteUsers(ctx context.Context, req *rpcapi.AbleUsersRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.UserInfoService.DeleteUsers(req.GetUuidList())
	return reply(message, code, nil)
}

func (s *UserService) SetAdmin(ctx context.Context, req *rpcapi.AbleUsersRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.UserInfoService.SetAdmin(req.GetUuidList(), int8(req.GetIsAdmin()))
	return reply(message, code, nil)
}

func (s *UserService) SendSmsCode(ctx context.Context, req *rpcapi.SendSmsCodeRequest) (*rpcapi.Reply, error) {
	message, code := gormservice.UserInfoService.SendSmsCode(req.GetTelephone())
	return reply(message, code, nil)
}
