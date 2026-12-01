package rpcservice

import (
	"xiaotao-talk/internal/dto/request"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

type ContactService struct{}

func (s *ContactService) Call(req *rpcapi.Request, reply *rpcapi.Reply) error {
	switch req.Operation {
	case "GetUserList":
		input, err := decode[request.OwnlistRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.UserContactService.GetUserList(input.OwnerId)
		return set(reply, message, code, data)
	case "LoadMyJoinedGroup":
		input, err := decode[request.OwnlistRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.UserContactService.LoadMyJoinedGroup(input.OwnerId)
		return set(reply, message, code, data)
	case "GetContactInfo":
		input, err := decode[request.GetContactInfoRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.UserContactService.GetContactInfo(input.ContactId)
		return set(reply, message, code, data)
	case "DeleteContact":
		input, err := decode[request.DeleteContactRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserContactService.DeleteContact(input.OwnerId, input.ContactId)
		return set(reply, message, code, nil)
	case "ApplyContact":
		input, err := decode[request.ApplyContactRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserContactService.ApplyContact(input)
		return set(reply, message, code, nil)
	case "GetNewContactList":
		input, err := decode[request.OwnlistRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.UserContactService.GetNewContactList(input.OwnerId)
		return set(reply, message, code, data)
	case "PassContactApply":
		input, err := decode[request.PassContactApplyRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserContactService.PassContactApply(input.OwnerId, input.ContactId)
		return set(reply, message, code, nil)
	case "RefuseContactApply":
		input, err := decode[request.PassContactApplyRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserContactService.RefuseContactApply(input.OwnerId, input.ContactId)
		return set(reply, message, code, nil)
	case "BlackContact":
		input, err := decode[request.BlackContactRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserContactService.BlackContact(input.OwnerId, input.ContactId)
		return set(reply, message, code, nil)
	case "CancelBlackContact":
		input, err := decode[request.BlackContactRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserContactService.CancelBlackContact(input.OwnerId, input.ContactId)
		return set(reply, message, code, nil)
	case "GetAddGroupList":
		input, err := decode[request.AddGroupListRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.UserContactService.GetAddGroupList(input.GroupId)
		return set(reply, message, code, data)
	case "BlackApply":
		input, err := decode[request.BlackApplyRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.UserContactService.BlackApply(input.OwnerId, input.ContactId)
		return set(reply, message, code, nil)
	case "GetCurContactListInChatRoom":
		input, err := decode[request.GetCurContactListInChatRoomRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.ChatRoomService.GetCurContactListInChatRoom(input.OwnerId, input.ContactId)
		return set(reply, message, code, data)
	default:
		return unsupported(rpcapi.ContactService, req.Operation)
	}
}
