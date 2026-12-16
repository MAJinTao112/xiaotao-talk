package rpcservice

import (
	"context"

	"xiaotao-talk/internal/dto/request"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

type MomentService struct {
	rpcapi.UnimplementedMomentServiceServer
	Directory MomentDirectory
}

func (s *MomentService) CreateMoment(ctx context.Context, req *rpcapi.CreateMomentRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req, s.Directory.ActiveUser); err != nil {
		return nil, err
	}
	input := request.CreateMomentRequest{
		UserId:    req.GetUserId(),
		Content:   req.GetContent(),
		MediaKeys: req.GetMediaKeys(),
	}
	message, data, code := gormservice.MomentService.CreateMoment(ctx, input)
	return reply(message, code, data)
}

func (s *MomentService) ListMoments(ctx context.Context, req *rpcapi.ListMomentsRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req, s.Directory.ActiveUser); err != nil {
		return nil, err
	}
	input := request.ListMomentsRequest{
		UserId:   req.GetUserId(),
		BeforeId: req.GetBeforeId(),
		Limit:    int(req.GetLimit()),
	}
	message, data, code := gormservice.MomentService.ListMoments(ctx, input)
	return reply(message, code, data)
}

func (s *MomentService) GetMomentDetail(ctx context.Context, req *rpcapi.MomentDetailRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req, s.Directory.ActiveUser); err != nil {
		return nil, err
	}
	input := request.MomentDetailRequest{
		UserId:     req.GetUserId(),
		MomentUuid: req.GetMomentUuid(),
	}
	message, data, code := gormservice.MomentService.GetMomentDetail(ctx, input)
	return reply(message, code, data)
}

func (s *MomentService) ToggleLike(ctx context.Context, req *rpcapi.ToggleMomentLikeRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req, s.Directory.ActiveUser); err != nil {
		return nil, err
	}
	input := request.ToggleMomentLikeRequest{
		UserId:     req.GetUserId(),
		MomentUuid: req.GetMomentUuid(),
		Action:     req.GetAction(),
	}
	message, data, code := gormservice.MomentService.ToggleLike(ctx, input)
	return reply(message, code, data)
}

func (s *MomentService) AddComment(ctx context.Context, req *rpcapi.CommentMomentRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req, s.Directory.ActiveUser); err != nil {
		return nil, err
	}
	input := request.CommentMomentRequest{
		UserId:     req.GetUserId(),
		MomentUuid: req.GetMomentUuid(),
		Content:    req.GetContent(),
	}
	message, data, code := gormservice.MomentService.AddComment(ctx, input)
	return reply(message, code, data)
}

func (s *MomentService) DeleteMoment(ctx context.Context, req *rpcapi.DeleteMomentRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req, s.Directory.ActiveUser); err != nil {
		return nil, err
	}
	input := request.DeleteMomentRequest{
		UserId:     req.GetUserId(),
		MomentUuid: req.GetMomentUuid(),
	}
	message, code := gormservice.MomentService.DeleteMoment(ctx, input)
	return reply(message, code, nil)
}

func (s *MomentService) ListNotifications(ctx context.Context, req *rpcapi.ListMomentNotificationsRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req, s.Directory.ActiveUser); err != nil {
		return nil, err
	}
	message, data, code := gormservice.MomentService.ListNotifications(ctx, req.GetUserId(), req.GetBeforeId(), req.GetCountOnly())
	return reply(message, code, data)
}

func (s *MomentService) ReadNotifications(ctx context.Context, req *rpcapi.ReadMomentNotificationsRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req, s.Directory.ActiveUser); err != nil {
		return nil, err
	}
	message, code := gormservice.MomentService.ReadNotifications(ctx, req.GetUserId(), req.GetIds())
	return reply(message, code, nil)
}
