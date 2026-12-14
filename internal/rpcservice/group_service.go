package rpcservice

import (
	"context"

	"xiaotao-talk/internal/dto/request"
	gormservice "xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

type GroupService struct {
	rpcapi.UnimplementedGroupServiceServer
}

func (s *GroupService) CreateGroup(ctx context.Context, req *rpcapi.CreateGroupRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	input := request.CreateGroupRequest{
		OwnerId: req.GetOwnerId(),
		Name:    req.GetName(),
		Notice:  req.GetNotice(),
		AddMode: int8(req.GetAddMode()),
		Avatar:  req.GetAvatar(),
	}
	message, code := gormservice.GroupInfoService.CreateGroup(input)
	return reply(message, code, nil)
}

func (s *GroupService) LoadMyGroup(ctx context.Context, req *rpcapi.OwnlistRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.GroupInfoService.LoadMyGroup(req.GetOwnerId())
	return reply(message, code, data)
}

func (s *GroupService) CheckGroupAddMode(ctx context.Context, req *rpcapi.CheckGroupAddModeRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.GroupInfoService.CheckGroupAddMode(req.GetGroupId())
	return reply(message, code, data)
}

func (s *GroupService) EnterGroupDirectly(ctx context.Context, req *rpcapi.EnterGroupDirectlyRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.GroupInfoService.EnterGroupDirectly(req.GetOwnerId(), req.GetContactId())
	return reply(message, code, nil)
}

func (s *GroupService) LeaveGroup(ctx context.Context, req *rpcapi.LeaveGroupRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.GroupInfoService.LeaveGroup(req.GetUserId(), req.GetGroupId())
	return reply(message, code, nil)
}

func (s *GroupService) DismissGroup(ctx context.Context, req *rpcapi.DismissGroupRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.GroupInfoService.DismissGroup(req.GetOwnerId(), req.GetGroupId())
	return reply(message, code, nil)
}

func (s *GroupService) GetGroupInfo(ctx context.Context, req *rpcapi.GetGroupInfoRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.GroupInfoService.GetGroupInfo(req.GetGroupId())
	return reply(message, code, data)
}

func (s *GroupService) GetGroupInfoList(ctx context.Context, req *rpcapi.Empty) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.GroupInfoService.GetGroupInfoList()
	return reply(message, code, data)
}

func (s *GroupService) DeleteGroups(ctx context.Context, req *rpcapi.DeleteGroupsRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.GroupInfoService.DeleteGroups(req.GetUuidList())
	return reply(message, code, nil)
}

func (s *GroupService) SetGroupsStatus(ctx context.Context, req *rpcapi.SetGroupsStatusRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, code := gormservice.GroupInfoService.SetGroupsStatus(req.GetUuidList(), int8(req.GetStatus()))
	return reply(message, code, nil)
}

func (s *GroupService) UpdateGroupInfo(ctx context.Context, req *rpcapi.UpdateGroupInfoRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	input := request.UpdateGroupInfoRequest{
		OwnerId: req.GetOwnerId(),
		Uuid:    req.GetUuid(),
		Name:    req.GetName(),
		Avatar:  req.GetAvatar(),
		AddMode: int8(req.GetAddMode()),
		Notice:  req.GetNotice(),
	}
	message, code := gormservice.GroupInfoService.UpdateGroupInfo(input)
	return reply(message, code, nil)
}

func (s *GroupService) GetGroupMemberList(ctx context.Context, req *rpcapi.GetGroupMemberListRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	message, data, code := gormservice.GroupInfoService.GetGroupMemberList(req.GetGroupId())
	return reply(message, code, data)
}

func (s *GroupService) RemoveGroupMembers(ctx context.Context, req *rpcapi.RemoveGroupMembersRequest) (*rpcapi.Reply, error) {
	if err := authorize(ctx, req); err != nil {
		return nil, err
	}
	input := request.RemoveGroupMembersRequest{
		GroupId:  req.GetGroupId(),
		OwnerId:  req.GetOwnerId(),
		UuidList: req.GetUuidList(),
	}
	message, code := gormservice.GroupInfoService.RemoveGroupMembers(input)
	return reply(message, code, nil)
}
