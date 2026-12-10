package rpcservice

import (
	"xiaotao-talk/internal/dto/request"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

type MomentService struct{}

func (s *MomentService) Call(req *rpcapi.Request, reply *rpcapi.Reply) error {
	switch req.Operation {
	case "CreateMoment":
		input, err := decode[request.CreateMomentRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.MomentService.CreateMoment(input)
		return set(reply, message, code, data)
	case "ListMoments":
		input, err := decode[request.ListMomentsRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.MomentService.ListMoments(input)
		return set(reply, message, code, data)
	case "GetMomentDetail":
		input, err := decode[request.MomentDetailRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.MomentService.GetMomentDetail(input)
		return set(reply, message, code, data)
	case "ToggleLike":
		input, err := decode[request.ToggleMomentLikeRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.MomentService.ToggleLike(input)
		return set(reply, message, code, data)
	case "AddComment":
		input, err := decode[request.CommentMomentRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.MomentService.AddComment(input)
		return set(reply, message, code, data)
	case "DeleteMoment":
		input, err := decode[request.DeleteMomentRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.MomentService.DeleteMoment(input)
		return set(reply, message, code, nil)
	default:
		return unsupported(rpcapi.MomentService, req.Operation)
	}
}
