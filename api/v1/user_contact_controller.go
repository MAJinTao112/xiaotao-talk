package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/pkg/rpcapi"
)

func GetUserList(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.OwnlistRequest{}, businessRPC.Contact().GetUserList)
}

func LoadMyJoinedGroup(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.OwnlistRequest{}, businessRPC.Contact().LoadMyJoinedGroup)
}

func GetContactInfo(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.GetContactInfoRequest{}, businessRPC.Contact().GetContactInfo)
}

func DeleteContact(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.DeleteContactRequest{}, businessRPC.Contact().DeleteContact)
}

func ApplyContact(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.ApplyContactRequest{}, businessRPC.Contact().ApplyContact)
}

func GetNewContactList(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.OwnlistRequest{}, businessRPC.Contact().GetNewContactList)
}

func PassContactApply(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.PassContactApplyRequest{}, businessRPC.Contact().PassContactApply)
}

func RefuseContactApply(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.PassContactApplyRequest{}, businessRPC.Contact().RefuseContactApply)
}

func BlackContact(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.BlackContactRequest{}, businessRPC.Contact().BlackContact)
}

func CancelBlackContact(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.BlackContactRequest{}, businessRPC.Contact().CancelBlackContact)
}

func GetAddGroupList(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.AddGroupListRequest{}, businessRPC.Contact().GetAddGroupList)
}

func BlackApply(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.BlackApplyRequest{}, businessRPC.Contact().BlackApply)
}
