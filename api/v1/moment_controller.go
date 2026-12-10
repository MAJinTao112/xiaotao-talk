package v1

import (
	"github.com/gin-gonic/gin"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/service/gorm"
	"xiaotao-talk/pkg/rpcapi"
)

// UploadMomentImage 上传动态图片（校验真实图片格式与 10MB 大小限制）
func UploadMomentImage(c *gin.Context) {
	actor := currentActor(c)
	message, data, ret := gorm.MomentService.UploadMomentImage(c, actor.Uuid)
	JsonBack(c, message, ret, data)
}

// GetMomentImage 按动态可见性与删除状态访问动态图片
func GetMomentImage(c *gin.Context) {
	actor := currentActor(c)
	gorm.MomentService.ServeMomentImage(c, actor.Uuid, c.Param("mediaKey"))
}

// CreateMoment 发布好友动态
func CreateMoment(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.MomentService, "CreateMoment", &request.CreateMomentRequest{})
}

// ListMoments 按时间倒序分页获取本人及正常好友动态
func ListMoments(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.MomentService, "ListMoments", &request.ListMomentsRequest{})
}

// GetMomentDetail 获取单条动态详情（检查本人/好友可见权限与删除状态）
func GetMomentDetail(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.MomentService, "GetMomentDetail", &request.MomentDetailRequest{})
}

// ToggleMomentLike 点赞或取消点赞动态
func ToggleMomentLike(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.MomentService, "ToggleLike", &request.ToggleMomentLikeRequest{})
}

// CommentMoment 评论动态
func CommentMoment(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.MomentService, "AddComment", &request.CommentMomentRequest{})
}

// DeleteMoment 删除本人发布的动态
func DeleteMoment(c *gin.Context) {
	bindAndCallRPC(c, rpcapi.MomentService, "DeleteMoment", &request.DeleteMomentRequest{})
}
