package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/pkg/rpcapi"
)

// CreateMoment 发布好友动态
func CreateMoment(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.CreateMomentRequest{}, businessRPC.Moment().CreateMoment)
}

// ListMoments 按时间倒序分页获取本人及正常好友动态
func ListMoments(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.ListMomentsRequest{}, businessRPC.Moment().ListMoments)
}

// GetMomentDetail 获取单条动态详情（检查本人/好友可见权限与删除状态）
func GetMomentDetail(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.MomentDetailRequest{}, businessRPC.Moment().GetMomentDetail)
}

// ToggleMomentLike 点赞或取消点赞动态
func ToggleMomentLike(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.ToggleMomentLikeRequest{}, businessRPC.Moment().ToggleLike)
}

// CommentMoment 评论动态
func CommentMoment(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.CommentMomentRequest{}, businessRPC.Moment().AddComment)
}

// DeleteMoment 删除本人发布的动态
func DeleteMoment(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.DeleteMomentRequest{}, businessRPC.Moment().DeleteMoment)
}

func ListMomentNotifications(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.ListMomentNotificationsRequest{}, businessRPC.Moment().ListNotifications)
}

func ReadMomentNotifications(c *gin.Context) {
	bindAndCallRPC(c, &rpcapi.ReadMomentNotificationsRequest{}, businessRPC.Moment().ReadNotifications)
}
