package rpcservice

import (
	"xiaotao-talk/internal/dto/request"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

type GroupService struct{}

func (s *GroupService) Call(req *rpcapi.Request, reply *rpcapi.Reply) error {
	switch req.Operation {
	case "CreateGroup":
		input, err := decode[request.CreateGroupRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.GroupInfoService.CreateGroup(input)
		return set(reply, message, code, nil)
	case "LoadMyGroup":
		input, err := decode[request.OwnlistRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.GroupInfoService.LoadMyGroup(input.OwnerId)
		return set(reply, message, code, data)
	case "CheckGroupAddMode":
		input, err := decode[request.CheckGroupAddModeRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.GroupInfoService.CheckGroupAddMode(input.GroupId)
		return set(reply, message, code, data)
	case "EnterGroupDirectly":
		input, err := decode[request.EnterGroupDirectlyRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.GroupInfoService.EnterGroupDirectly(input.OwnerId, input.ContactId)
		return set(reply, message, code, nil)
	case "LeaveGroup":
		input, err := decode[request.LeaveGroupRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.GroupInfoService.LeaveGroup(input.UserId, input.GroupId)
		return set(reply, message, code, nil)
	case "DismissGroup":
		input, err := decode[request.DismissGroupRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.GroupInfoService.DismissGroup(input.OwnerId, input.GroupId)
		return set(reply, message, code, nil)
	case "GetGroupInfo":
		input, err := decode[request.GetGroupInfoRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.GroupInfoService.GetGroupInfo(input.GroupId)
		return set(reply, message, code, data)
	case "GetGroupInfoList":
		message, data, code := gormservice.GroupInfoService.GetGroupInfoList()
		return set(reply, message, code, data)
	case "DeleteGroups":
		input, err := decode[request.DeleteGroupsRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.GroupInfoService.DeleteGroups(input.UuidList)
		return set(reply, message, code, nil)
	case "SetGroupsStatus":
		input, err := decode[request.SetGroupsStatusRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.GroupInfoService.SetGroupsStatus(input.UuidList, input.Status)
		return set(reply, message, code, nil)
	case "UpdateGroupInfo":
		input, err := decode[request.UpdateGroupInfoRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.GroupInfoService.UpdateGroupInfo(input)
		return set(reply, message, code, nil)
	case "GetGroupMemberList":
		input, err := decode[request.GetGroupMemberListRequest](req)
		if err != nil {
			return err
		}
		message, data, code := gormservice.GroupInfoService.GetGroupMemberList(input.GroupId)
		return set(reply, message, code, data)
	case "RemoveGroupMembers":
		input, err := decode[request.RemoveGroupMembersRequest](req)
		if err != nil {
			return err
		}
		message, code := gormservice.GroupInfoService.RemoveGroupMembers(input)
		return set(reply, message, code, nil)
	default:
		return unsupported(rpcapi.GroupService, req.Operation)
	}
}
