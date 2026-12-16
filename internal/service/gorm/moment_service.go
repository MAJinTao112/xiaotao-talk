package gorm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"xiaotao-talk/internal/access"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/dto/request"
	"xiaotao-talk/internal/dto/respond"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/util/random"
	"xiaotao-talk/pkg/zlog"
)

type MomentDirectory interface {
	NotifyActivity(context.Context, string, string)
	ActiveUser(context.Context, string) (model.UserInfo, error)
	CanView(context.Context, string, string) error
	VisibleAuthors(context.Context, string) ([]string, error)
	Profiles(context.Context, []string) (map[string]model.UserInfo, error)
}

type momentService struct{ directory MomentDirectory }

var MomentService = new(momentService)

// ConfigureMomentDirectory is called before the Moment listeners start.
func ConfigureMomentDirectory(directory MomentDirectory) { MomentService.directory = directory }

const (
	defaultMomentPageLimit = 10
	maxMomentPageLimit     = 50
	maxMomentContentRunes  = 1000
	maxMomentImages        = 9
	maxMomentCommentRunes  = 500
)

func normalizeMomentLimit(limit int) int {
	if limit <= 0 {
		return defaultMomentPageLimit
	}
	if limit > maxMomentPageLimit {
		return maxMomentPageLimit
	}
	return limit
}

// UploadMomentImage validates image format & size and stores a draft moment image
// outside public static mounts.
func (s *momentService) UploadMomentImage(c *gin.Context, ownerID string) (string, map[string]any, int) {
	if ownerID == "" {
		return "未授权请求", nil, -3
	}
	saved, err := readAndSaveValidatedImage(c, "moments", "MI")
	if err != nil {
		if errors.Is(err, ErrImageRequired) || errors.Is(err, ErrImageTooLarge) || errors.Is(err, ErrImageBadFormat) {
			return err.Error(), nil, -2
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	record := model.MomentMedia{
		MediaKey:    saved.Key,
		OwnerId:     ownerID,
		MomentUuid:  "",
		FilePath:    saved.RelPath,
		ContentType: saved.ContentType,
		OrigName:    saved.OrigName,
		FileSize:    saved.Size,
		CreatedAt:   time.Now(),
	}
	if err := dao.GormDB.WithContext(c.Request.Context()).Create(&record).Error; err != nil {
		_ = os.Remove(saved.AbsPath)
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	urlPath := "/moment/image/" + saved.Key
	return "图片上传成功", map[string]any{
		"media_key": saved.Key,
		"url":       urlPath,
		"file_name": saved.OrigName,
		"file_size": formatHumanBytes(saved.Size),
	}, 0
}

// ServeMomentImage enforces visibility (self or active mutual friend) and
// non-deleted moment status before streaming a moment image.
func (s *momentService) ServeMomentImage(c *gin.Context, actorID, mediaKey string) {
	mediaKey = strings.TrimSpace(mediaKey)
	if actorID == "" || mediaKey == "" {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "message": "图片不存在"})
		return
	}

	var media model.MomentMedia
	if err := dao.GormDB.WithContext(c.Request.Context()).Where("media_key = ?", mediaKey).First(&media).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "message": "图片不存在"})
			return
		}
		zlog.Error(err.Error())
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": 500, "message": constants.SYSTEM_ERROR})
		return
	}

	if media.MomentUuid == "" {
		// Draft image not yet attached to a published moment: only the uploader may preview it.
		if media.OwnerId != actorID {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "message": "无权访问该图片"})
			return
		}
	} else {
		var moment model.Moment
		if err := dao.GormDB.WithContext(c.Request.Context()).Where("uuid = ?", media.MomentUuid).First(&moment).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Moment was deleted or does not exist: old image links become inaccessible immediately.
				c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "message": "动态不存在或已删除"})
				return
			}
			zlog.Error(err.Error())
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": 500, "message": constants.SYSTEM_ERROR})
			return
		}
		if err := s.directory.CanView(c.Request.Context(), actorID, moment.UserId); err != nil {
			if errors.Is(err, access.ErrForbidden) {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "message": "无权查看该动态图片"})
			} else {
				zlog.Error(err.Error())
				c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"code": 503, "message": constants.SYSTEM_ERROR})
			}
			return
		}
	}

	absPath, err := resolveProtectedMediaPath(media.FilePath)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "message": "图片不存在"})
		return
	}
	f, err := os.Open(absPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"code": 404, "message": "图片不存在"})
			return
		}
		zlog.Error(err.Error())
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": 500, "message": constants.SYSTEM_ERROR})
		return
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": 500, "message": constants.SYSTEM_ERROR})
		return
	}

	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.DataFromReader(http.StatusOK, stat.Size(), media.ContentType, f, nil)
}

// CreateMoment publishes a new text/image moment owned by req.UserId.
func (s *momentService) CreateMoment(ctx context.Context, req request.CreateMomentRequest) (string, *respond.MomentItemRespond, int) {
	content := strings.TrimSpace(req.Content)
	if utf8.RuneCountInString(content) > maxMomentContentRunes {
		return "动态文字不能超过1000字", nil, -2
	}

	cleanKeys := make([]string, 0, len(req.MediaKeys))
	seen := make(map[string]struct{}, len(req.MediaKeys))
	for _, k := range req.MediaKeys {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		if _, exists := seen[k]; exists {
			return "动态包含重复图片", nil, -2
		}
		seen[k] = struct{}{}
		cleanKeys = append(cleanKeys, k)
	}
	if len(cleanKeys) > maxMomentImages {
		return "单条动态最多上传9张图片", nil, -2
	}
	if content == "" && len(cleanKeys) == 0 {
		return "动态内容或图片至少填写一项", nil, -2
	}

	rawKeys, err := json.Marshal(cleanKeys)
	if err != nil {
		return constants.SYSTEM_ERROR, nil, -1
	}

	var created model.Moment
	var badMediaMsg string
	txErr := dao.GormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		momentUUID := fmt.Sprintf("MO%s", random.GetNowAndLenRandomString(10))
		if len(cleanKeys) > 0 {
			var medias []model.MomentMedia
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("media_key IN ?", cleanKeys).
				Find(&medias).Error; err != nil {
				return err
			}
			if len(medias) != len(cleanKeys) {
				badMediaMsg = "部分图片不存在，请重新上传"
				return nil
			}
			for _, m := range medias {
				if m.OwnerId != req.UserId || m.MomentUuid != "" {
					badMediaMsg = "图片归属校验失败，请重新上传"
					return nil
				}
			}
			if err := tx.Model(&model.MomentMedia{}).
				Where("media_key IN ? AND owner_id = ? AND moment_uuid = ''", cleanKeys, req.UserId).
				Update("moment_uuid", momentUUID).Error; err != nil {
				return err
			}
		}

		created = model.Moment{
			Uuid:      momentUUID,
			UserId:    req.UserId,
			Content:   content,
			MediaKeys: rawKeys,
			CreatedAt: time.Now(),
		}
		return tx.Create(&created).Error
	})
	if txErr != nil {
		zlog.Error(txErr.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	if badMediaMsg != "" {
		return badMediaMsg, nil, -2
	}

	items, err := s.hydrateMoments(ctx, []model.Moment{created}, req.UserId)
	if err != nil || len(items) == 0 {
		if err != nil {
			zlog.Error(err.Error())
		}
		return constants.SYSTEM_ERROR, nil, -1
	}
	return "发布动态成功", &items[0], 0
}

// ListMoments returns reverse-chronological moments visible to req.UserId
// (only self and active mutual friends).
func (s *momentService) ListMoments(ctx context.Context, req request.ListMomentsRequest) (string, *respond.ListMomentsRespond, int) {
	authorIDs, err := s.directory.VisibleAuthors(ctx, req.UserId)
	if err != nil {
		if errors.Is(err, access.ErrForbidden) {
			return "无权访问动态", nil, -3
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	limit := normalizeMomentLimit(req.Limit)
	query := dao.GormDB.WithContext(ctx).Model(&model.Moment{}).Where("user_id IN ?", authorIDs)
	if req.BeforeId > 0 {
		query = query.Where("id < ?", req.BeforeId)
	}
	var rows []model.Moment
	if err := query.Order("id DESC").Limit(limit + 1).Find(&rows).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	hasMore := false
	var nextBeforeID int64
	if len(rows) > limit {
		hasMore = true
		rows = rows[:limit]
	}
	if len(rows) > 0 {
		nextBeforeID = rows[len(rows)-1].Id
	}

	items, err := s.hydrateMoments(ctx, rows, req.UserId)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	return "获取动态列表成功", &respond.ListMomentsRespond{
		Items:        items,
		HasMore:      hasMore,
		NextBeforeId: nextBeforeID,
	}, 0
}

// GetMomentDetail loads a single moment after checking non-deleted state and
// viewer visibility permission.
func (s *momentService) GetMomentDetail(ctx context.Context, req request.MomentDetailRequest) (string, *respond.MomentItemRespond, int) {
	moment, errMsg, code := s.loadAccessibleMoment(ctx, req.UserId, req.MomentUuid)
	if code != 0 {
		return errMsg, nil, code
	}
	items, err := s.hydrateMoments(ctx, []model.Moment{moment}, req.UserId)
	if err != nil || len(items) == 0 {
		if err != nil {
			zlog.Error(err.Error())
		}
		return constants.SYSTEM_ERROR, nil, -1
	}
	return "获取动态详情成功", &items[0], 0
}

// ToggleLike likes or unlikes a moment visible to req.UserId, relying on the
// database unique constraint (moment_uuid, user_id) to prevent duplicate likes.
func (s *momentService) ToggleLike(ctx context.Context, req request.ToggleMomentLikeRequest) (string, *respond.MomentItemRespond, int) {
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action != "like" && action != "unlike" {
		return "无效的点赞操作", nil, -2
	}
	moment, errMsg, code := s.loadAccessibleMoment(ctx, req.UserId, req.MomentUuid)
	if code != 0 {
		return errMsg, nil, code
	}

	adding := action == "like"
	if err := s.changeInteraction(ctx, moment, req.UserId, "", adding, func(tx *gorm.DB) *gorm.DB {
		if adding {
			return tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "moment_uuid"}, {Name: "user_id"}}, DoNothing: true,
			}).Create(&model.MomentLike{MomentUuid: moment.Uuid, UserId: req.UserId})
		}
		return tx.Where("moment_uuid = ? AND user_id = ?", moment.Uuid, req.UserId).Delete(&model.MomentLike{})
	}); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "动态不存在或已删除", nil, -4
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	items, err := s.hydrateMoments(ctx, []model.Moment{moment}, req.UserId)
	if err != nil || len(items) == 0 {
		if err != nil {
			zlog.Error(err.Error())
		}
		return constants.SYSTEM_ERROR, nil, -1
	}
	if action == "like" {
		return "点赞成功", &items[0], 0
	}
	return "已取消点赞", &items[0], 0
}

// AddComment appends a comment to a moment visible to req.UserId.
func (s *momentService) AddComment(ctx context.Context, req request.CommentMomentRequest) (string, *respond.MomentItemRespond, int) {
	content := strings.TrimSpace(req.Content)
	if content == "" {
		return "评论内容不能为空", nil, -2
	}
	if utf8.RuneCountInString(content) > maxMomentCommentRunes {
		return "评论内容不能超过500字", nil, -2
	}
	moment, errMsg, code := s.loadAccessibleMoment(ctx, req.UserId, req.MomentUuid)
	if code != 0 {
		return errMsg, nil, code
	}

	comment := model.MomentComment{
		Uuid:       fmt.Sprintf("MC%s", random.GetNowAndLenRandomString(10)),
		MomentUuid: moment.Uuid,
		UserId:     req.UserId,
		Content:    content,
		CreatedAt:  time.Now(),
	}
	if err := s.changeInteraction(ctx, moment, req.UserId, comment.Uuid, true, func(tx *gorm.DB) *gorm.DB {
		return tx.Create(&comment)
	}); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "动态不存在或已删除", nil, -4
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}

	items, err := s.hydrateMoments(ctx, []model.Moment{moment}, req.UserId)
	if err != nil || len(items) == 0 {
		if err != nil {
			zlog.Error(err.Error())
		}
		return constants.SYSTEM_ERROR, nil, -1
	}
	return "评论成功", &items[0], 0
}

// DeleteMoment soft-deletes a moment owned by req.UserId.
func (s *momentService) DeleteMoment(ctx context.Context, req request.DeleteMomentRequest) (string, int) {
	momentUUID := strings.TrimSpace(req.MomentUuid)
	if req.UserId == "" || momentUUID == "" {
		return "动态ID不能为空", -2
	}
	var moment model.Moment
	if err := dao.GormDB.WithContext(ctx).Unscoped().Where("uuid = ?", momentUUID).First(&moment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "动态不存在", -4
		}
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	if moment.UserId != req.UserId {
		return "只能删除自己的动态", -3
	}
	if moment.DeletedAt.Valid {
		return "删除动态成功", 0
	}
	if err := dao.GormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&moment).Error; err != nil {
			return err
		}
		return momentNotices(tx, req.UserId).Where("moment_uuid = ?", momentUUID).Delete(&model.MomentNotification{}).Error
	}); err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "删除动态成功", 0
}

func (s *momentService) loadAccessibleMoment(ctx context.Context, viewerID, momentUUID string) (model.Moment, string, int) {
	momentUUID = strings.TrimSpace(momentUUID)
	if viewerID == "" || momentUUID == "" {
		return model.Moment{}, "动态ID不能为空", -2
	}
	var moment model.Moment
	if err := dao.GormDB.WithContext(ctx).Where("uuid = ?", momentUUID).First(&moment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Moment{}, "动态不存在或已删除", -4
		}
		zlog.Error(err.Error())
		return model.Moment{}, constants.SYSTEM_ERROR, -1
	}
	if err := s.directory.CanView(ctx, viewerID, moment.UserId); err != nil {
		if errors.Is(err, access.ErrForbidden) {
			return model.Moment{}, "无权访问该动态", -3
		}
		zlog.Error(err.Error())
		return model.Moment{}, constants.SYSTEM_ERROR, -1
	}
	return moment, "", 0
}

func (s *momentService) hydrateMoments(ctx context.Context, moments []model.Moment, viewerID string) ([]respond.MomentItemRespond, error) {
	if len(moments) == 0 {
		return []respond.MomentItemRespond{}, nil
	}

	momentUUIDs := make([]string, 0, len(moments))
	userIDSet := make(map[string]struct{}, len(moments))
	for _, m := range moments {
		momentUUIDs = append(momentUUIDs, m.Uuid)
		userIDSet[m.UserId] = struct{}{}
	}

	var likes []model.MomentLike
	if err := dao.GormDB.WithContext(ctx).Where("moment_uuid IN ?", momentUUIDs).
		Order("id ASC").
		Find(&likes).Error; err != nil {
		return nil, err
	}
	for _, l := range likes {
		userIDSet[l.UserId] = struct{}{}
	}

	var comments []model.MomentComment
	if err := dao.GormDB.WithContext(ctx).Where("moment_uuid IN ?", momentUUIDs).
		Order("id ASC").
		Find(&comments).Error; err != nil {
		return nil, err
	}
	for _, c := range comments {
		userIDSet[c.UserId] = struct{}{}
	}

	userIDs := make([]string, 0, len(userIDSet))
	for uid := range userIDSet {
		userIDs = append(userIDs, uid)
	}
	userMap, err := s.directory.Profiles(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	likesByMoment := make(map[string][]respond.MomentLikeUserRespond, len(moments))
	likedByViewer := make(map[string]bool, len(moments))
	for _, l := range likes {
		u := userMap[l.UserId]
		nickname := u.Nickname
		if nickname == "" {
			nickname = l.UserId
		}
		likesByMoment[l.MomentUuid] = append(likesByMoment[l.MomentUuid], respond.MomentLikeUserRespond{
			UserId:   l.UserId,
			Nickname: nickname,
		})
		if l.UserId == viewerID {
			likedByViewer[l.MomentUuid] = true
		}
	}

	commentsByMoment := make(map[string][]respond.MomentCommentRespond, len(moments))
	for _, c := range comments {
		u := userMap[c.UserId]
		nickname := u.Nickname
		if nickname == "" {
			nickname = c.UserId
		}
		commentsByMoment[c.MomentUuid] = append(commentsByMoment[c.MomentUuid], respond.MomentCommentRespond{
			Uuid:       c.Uuid,
			MomentUuid: c.MomentUuid,
			UserId:     c.UserId,
			Nickname:   nickname,
			Avatar:     u.Avatar,
			Content:    c.Content,
			CreatedAt:  c.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	out := make([]respond.MomentItemRespond, 0, len(moments))
	for _, m := range moments {
		author := userMap[m.UserId]
		nickname := author.Nickname
		if nickname == "" {
			nickname = m.UserId
		}
		var keys []string
		if len(m.MediaKeys) > 0 {
			_ = json.Unmarshal(m.MediaKeys, &keys)
		}
		imageUrls := make([]string, 0, len(keys))
		for _, k := range keys {
			if k != "" {
				imageUrls = append(imageUrls, "/moment/image/"+k)
			}
		}
		mLikes := likesByMoment[m.Uuid]
		if mLikes == nil {
			mLikes = []respond.MomentLikeUserRespond{}
		}
		mComments := commentsByMoment[m.Uuid]
		if mComments == nil {
			mComments = []respond.MomentCommentRespond{}
		}
		out = append(out, respond.MomentItemRespond{
			Id:        m.Id,
			Uuid:      m.Uuid,
			UserId:    m.UserId,
			Nickname:  nickname,
			Avatar:    author.Avatar,
			Content:   m.Content,
			ImageUrls: imageUrls,
			LikeCount: len(mLikes),
			LikedByMe: likedByViewer[m.Uuid],
			Likes:     mLikes,
			Comments:  mComments,
			CanDelete: m.UserId == viewerID,
			CreatedAt: m.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return out, nil
}
