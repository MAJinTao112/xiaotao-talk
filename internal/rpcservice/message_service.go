package rpcservice

import (
	"context"

	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

type MessageService struct {
	rpcapi.UnimplementedMessageServiceServer
}

func (s *MessageService) GetMessageList(ctx context.Context, req *rpcapi.GetMessageListRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.MessageService.GetMessageList(req.GetUserOneId(), req.GetUserTwoId(), req.GetAfterSeq(), int(req.GetLimit()))
	return reply(message, code, data)
}

func (s *MessageService) GetGroupMessageList(ctx context.Context, req *rpcapi.GetGroupMessageListRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.MessageService.GetGroupMessageList(req.GetGroupId(), req.GetAfterSeq(), int(req.GetLimit()))
	return reply(message, code, data)
}

func (s *MessageService) RecallMessage(ctx context.Context, req *rpcapi.RecallMessageRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.MessageService.RecallMessage(req.GetUserId(), req.GetMessageUuid())
	return reply(message, code, data)
}
