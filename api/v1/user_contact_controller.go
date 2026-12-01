package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/pkg/rpcapi"
)

func GetUserList(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "GetUserList", &request.OwnlistRequest{})
}

func LoadMyJoinedGroup(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "LoadMyJoinedGroup", &request.OwnlistRequest{})
}

func GetContactInfo(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "GetContactInfo", &request.GetContactInfoRequest{})
}

func DeleteContact(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "DeleteContact", &request.DeleteContactRequest{})
}

func ApplyContact(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "ApplyContact", &request.ApplyContactRequest{})
}

func GetNewContactList(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "GetNewContactList", &request.OwnlistRequest{})
}

func PassContactApply(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "PassContactApply", &request.PassContactApplyRequest{})
}

func RefuseContactApply(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "RefuseContactApply", &request.PassContactApplyRequest{})
}

func BlackContact(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "BlackContact", &request.BlackContactRequest{})
}

func CancelBlackContact(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "CancelBlackContact", &request.BlackContactRequest{})
}

func GetAddGroupList(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "GetAddGroupList", &request.AddGroupListRequest{})
}

func BlackApply(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.ContactService, "BlackApply", &request.BlackApplyRequest{})
}
