package rpcservice

import (
	"xiaotao-talk/internal/dto/request"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

type SessionService struct{}

func (s *SessionService) Call(req *rpcapi.Request, reply *rpcapi.Reply) error {
	switch req.Operation {
	case "OpenSession":
		input, err := decode[request.OpenSessionRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.SessionService.OpenSession(input)
		return set(reply, message, code, data)
	case "GetUserSessionList":
		input, err := decode[request.OwnlistRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.SessionService.GetUserSessionList(input.OwnerId)
		return set(reply, message, code, data)
	case "GetGroupSessionList":
		input, err := decode[request.OwnlistRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.SessionService.GetGroupSessionList(input.OwnerId)
		return set(reply, message, code, data)
	case "DeleteSession":
		input, err := decode[request.DeleteSessionRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.SessionService.DeleteSession(input.OwnerId, input.SessionId)
		return set(reply, message, code, nil)
	case "CheckOpenSessionAllowed":
		input, err := decode[request.CreateSessionRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.SessionService.CheckOpenSessionAllowed(input.SendId, input.ReceiveId)
		return set(reply, message, code, data)
	case "MarkRead":
		input, err := decode[request.MarkReadRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.SessionService.MarkRead(input.UserId, input.TargetId, input.ReadSeq)
		return set(reply, message, code, data)
	default:
		return unsupported(rpcapi.SessionService, req.Operation)
	}
}
