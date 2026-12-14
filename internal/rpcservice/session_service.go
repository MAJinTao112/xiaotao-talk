package rpcservice

import (
	"context"

	"xiaotao-talk/internal/dto/request"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

type SessionService struct {
	rpcapi.UnimplementedSessionServiceServer
}

func (s *SessionService) OpenSession(ctx context.Context, req *rpcapi.OpenSessionRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	input := request.OpenSessionRequest{
		SendId:    req.GetSendId(),
		ReceiveId: req.GetReceiveId(),
	}
	message, data, code := gormservice.SessionService.OpenSession(input)
	return reply(message, code, data)
}

func (s *SessionService) GetUserSessionList(ctx context.Context, req *rpcapi.OwnlistRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.SessionService.GetUserSessionList(req.GetOwnerId())
	return reply(message, code, data)
}

func (s *SessionService) GetGroupSessionList(ctx context.Context, req *rpcapi.OwnlistRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.SessionService.GetGroupSessionList(req.GetOwnerId())
	return reply(message, code, data)
}

func (s *SessionService) DeleteSession(ctx context.Context, req *rpcapi.DeleteSessionRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.SessionService.DeleteSession(req.GetOwnerId(), req.GetSessionId())
	return reply(message, code, nil)
}

func (s *SessionService) CheckOpenSessionAllowed(ctx context.Context, req *rpcapi.CreateSessionRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.SessionService.CheckOpenSessionAllowed(req.GetSendId(), req.GetReceiveId())
	return reply(message, code, data)
}

func (s *SessionService) MarkRead(ctx context.Context, req *rpcapi.MarkReadRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.SessionService.MarkRead(req.GetUserId(), req.GetTargetId(), req.GetReadSeq())
	return reply(message, code, data)
}
