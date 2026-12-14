package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/pkg/rpcapi"
)

func CreateGroup(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.CreateGroupRequest{}, businessRPC.Group().CreateGroup)
}

func LoadMyGroup(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.OwnlistRequest{}, businessRPC.Group().LoadMyGroup)
}

func CheckGroupAddMode(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.CheckGroupAddModeRequest{}, businessRPC.Group().CheckGroupAddMode)
}

func EnterGroupDirectly(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.EnterGroupDirectlyRequest{}, businessRPC.Group().EnterGroupDirectly)
}

func LeaveGroup(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.LeaveGroupRequest{}, businessRPC.Group().LeaveGroup)
}

func DismissGroup(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.DismissGroupRequest{}, businessRPC.Group().DismissGroup)
}

func GetGroupInfo(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.GetGroupInfoRequest{}, businessRPC.Group().GetGroupInfo)
}

func GetGroupInfoList(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.Empty{}, businessRPC.Group().GetGroupInfoList)
}

func DeleteGroups(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.DeleteGroupsRequest{}, businessRPC.Group().DeleteGroups)
}

func SetGroupsStatus(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.SetGroupsStatusRequest{}, businessRPC.Group().SetGroupsStatus)
}

func UpdateGroupInfo(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.UpdateGroupInfoRequest{}, businessRPC.Group().UpdateGroupInfo)
}

func GetGroupMemberList(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.GetGroupMemberListRequest{}, businessRPC.Group().GetGroupMemberList)
}

func RemoveGroupMembers(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.RemoveGroupMembersRequest{}, businessRPC.Group().RemoveGroupMembers)
}
