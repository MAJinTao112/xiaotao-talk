package rpcservice

import (
	"xiaotao-talk/internal/dto/request"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

type MessageService struct{}

func (s *MessageService) Call(req *rpcapi.Request, reply *rpcapi.Reply) error {
	switch req.Operation {
	case "GetMessageList":
		input, err := decode[request.GetMessageListRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.MessageService.GetMessageList(input.UserOneId, input.UserTwoId, input.AfterSeq, input.Limit)
		return set(reply, message, code, data)
	case "GetGroupMessageList":
		input, err := decode[request.GetGroupMessageListRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.MessageService.GetGroupMessageList(input.GroupId, input.AfterSeq, input.Limit)
		return set(reply, message, code, data)
	case "RecallMessage":
		input, err := decode[request.RecallMessageRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.MessageService.RecallMessage(input.UserId, input.MessageUuid)
		return set(reply, message, code, data)
	default:
		return unsupported(rpcapi.MessageService, req.Operation)
	}
}
