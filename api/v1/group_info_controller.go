package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/pkg/rpcapi"
)

func CreateGroup(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "CreateGroup", &request.CreateGroupRequest{})
}

func LoadMyGroup(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "LoadMyGroup", &request.OwnlistRequest{})
}

func CheckGroupAddMode(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "CheckGroupAddMode", &request.CheckGroupAddModeRequest{})
}

func EnterGroupDirectly(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "EnterGroupDirectly", &request.EnterGroupDirectlyRequest{})
}

func LeaveGroup(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "LeaveGroup", &request.LeaveGroupRequest{})
}

func DismissGroup(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "DismissGroup", &request.DismissGroupRequest{})
}

func GetGroupInfo(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "GetGroupInfo", &request.GetGroupInfoRequest{})
}

func GetGroupInfoList(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "GetGroupInfoList", nil)
}

func DeleteGroups(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "DeleteGroups", &request.DeleteGroupsRequest{})
}

func SetGroupsStatus(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "SetGroupsStatus", &request.SetGroupsStatusRequest{})
}

func UpdateGroupInfo(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "UpdateGroupInfo", &request.UpdateGroupInfoRequest{})
}

func GetGroupMemberList(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "GetGroupMemberList", &request.GetGroupMemberListRequest{})
}

func RemoveGroupMembers(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.GroupService, "RemoveGroupMembers", &request.RemoveGroupMembersRequest{})
}
