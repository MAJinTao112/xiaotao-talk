package rpcservice

import (
	"context"

	"xiaotao-talk/internal/dto/request"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

type ContactService struct {
	rpcapi.UnimplementedContactServiceServer
}

func (s *ContactService) GetUserList(ctx context.Context, req *rpcapi.OwnlistRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.UserContactService.GetUserList(req.GetOwnerId())
	return reply(message, code, data)
}

func (s *ContactService) LoadMyJoinedGroup(ctx context.Context, req *rpcapi.OwnlistRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.UserContactService.LoadMyJoinedGroup(req.GetOwnerId())
	return reply(message, code, data)
}

func (s *ContactService) GetContactInfo(ctx context.Context, req *rpcapi.GetContactInfoRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.UserContactService.GetContactInfo(req.GetContactId())
	return reply(message, code, data)
}

func (s *ContactService) DeleteContact(ctx context.Context, req *rpcapi.DeleteContactRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.UserContactService.DeleteContact(req.GetOwnerId(), req.GetContactId())
	return reply(message, code, nil)
}

func (s *ContactService) ApplyContact(ctx context.Context, req *rpcapi.ApplyContactRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	input := request.ApplyContactRequest{
		OwnerId:   req.GetOwnerId(),
		ContactId: req.GetContactId(),
		Message:   req.GetMessage(),
	}
	message, code := gormservice.UserContactService.ApplyContact(input)
	return reply(message, code, nil)
}

func (s *ContactService) GetNewContactList(ctx context.Context, req *rpcapi.OwnlistRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.UserContactService.GetNewContactList(req.GetOwnerId())
	return reply(message, code, data)
}

func (s *ContactService) PassContactApply(ctx context.Context, req *rpcapi.PassContactApplyRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.UserContactService.PassContactApply(req.GetOwnerId(), req.GetContactId())
	return reply(message, code, nil)
}

func (s *ContactService) RefuseContactApply(ctx context.Context, req *rpcapi.PassContactApplyRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.UserContactService.RefuseContactApply(req.GetOwnerId(), req.GetContactId())
	return reply(message, code, nil)
}

func (s *ContactService) BlackContact(ctx context.Context, req *rpcapi.BlackContactRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.UserContactService.BlackContact(req.GetOwnerId(), req.GetContactId())
	return reply(message, code, nil)
}

func (s *ContactService) CancelBlackContact(ctx context.Context, req *rpcapi.BlackContactRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.UserContactService.CancelBlackContact(req.GetOwnerId(), req.GetContactId())
	return reply(message, code, nil)
}

func (s *ContactService) GetAddGroupList(ctx context.Context, req *rpcapi.AddGroupListRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.UserContactService.GetAddGroupList(req.GetGroupId())
	return reply(message, code, data)
}

func (s *ContactService) BlackApply(ctx context.Context, req *rpcapi.BlackApplyRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.UserContactService.BlackApply(req.GetOwnerId(), req.GetContactId())
	return reply(message, code, nil)
}

func (s *ContactService) GetCurContactListInChatRoom(ctx context.Context, req *rpcapi.GetCurContactListInChatRoomRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.ChatRoomService.GetCurContactListInChatRoom(req.GetOwnerId(), req.GetContactId())
	return reply(message, code, data)
}
