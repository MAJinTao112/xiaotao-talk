package gorm

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"xiaotao-talk/internal/dao"
	"xiaotao-talk/internal/model"
	"xiaotao-talk/pkg/constants"
	"xiaotao-talk/pkg/zlog"
)

const notificationPageSize = 40

type momentNotice struct {
	ID          int64     `json:"id"`
	MomentUUID  string    `json:"moment_uuid"`
	CommentUUID string    `json:"comment_uuid,omitempty"`
	Nickname    string    `json:"nickname"`
	Content     string    `json:"content,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	Unread      bool      `json:"unread"`
}

type momentInbox struct {
	Items        []momentNotice `json:"items"`
	UnreadCount  int64          `json:"unread_count"`
	NextBeforeID int64          `json:"next_before_id"`
}

func momentNotices(db *gorm.DB, owner string) *gorm.DB {
	return db.Model(&model.MomentNotification{}).Where("owner_id = ?", owner)
}

func (s *momentService) ListNotifications(ctx context.Context, owner string, beforeID int64, countOnly bool) (string, *momentInbox, int) {
	inbox := &momentInbox{Items: []momentNotice{}}
	db := dao.GormDB.WithContext(ctx)
	if err := momentNotices(db, owner).Where("read_at IS NULL").Count(&inbox.UnreadCount).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	if countOnly {
		return "获取动态提醒成功", inbox, 0
	}
	query := momentNotices(db, owner).Order("id DESC").Limit(notificationPageSize + 1)
	if beforeID > 0 {
		query = query.Where("id < ?", beforeID)
	}
	var rows []model.MomentNotification
	if err := query.Find(&rows).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	if len(rows) > notificationPageSize {
		rows = rows[:notificationPageSize]
		inbox.NextBeforeID = rows[len(rows)-1].ID
	}
	if len(rows) == 0 {
		return "获取动态提醒成功", inbox, 0
	}

	profileIDs := make([]string, 0, len(rows))
	commentIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		profileIDs = append(profileIDs, row.ActorID)
		if row.CommentUUID != "" {
			commentIDs = append(commentIDs, row.CommentUUID)
		}
	}
	profiles, err := s.directory.Profiles(ctx, profileIDs)
	if err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, nil, -1
	}
	content := make(map[string]string, len(commentIDs))
	if len(commentIDs) > 0 {
		var comments []model.MomentComment
		if err := db.Select("uuid", "content").Where("uuid IN ?", commentIDs).Find(&comments).Error; err != nil {
			zlog.Error(err.Error())
			return constants.SYSTEM_ERROR, nil, -1
		}
		for _, comment := range comments {
			content[comment.Uuid] = comment.Content
		}
	}
	for _, row := range rows {
		name := profiles[row.ActorID].Nickname
		if name == "" {
			name = "一位好友"
		}
		inbox.Items = append(inbox.Items, momentNotice{
			ID: row.ID, MomentUUID: row.MomentUUID, CommentUUID: row.CommentUUID,
			Nickname: name, CreatedAt: row.CreatedAt, Unread: row.ReadAt == nil, Content: content[row.CommentUUID],
		})
	}
	return "获取动态提醒成功", inbox, 0
}

func (*momentService) ReadNotifications(ctx context.Context, owner string, ids []int64) (string, int) {
	if len(ids) == 0 || len(ids) > 100 {
		return "请选择有效的动态提醒", -2
	}
	for _, id := range ids {
		if id <= 0 {
			return "无效的动态提醒", -2
		}
	}
	if err := momentNotices(dao.GormDB.WithContext(ctx), owner).
		Where("id IN ? AND read_at IS NULL", ids).Update("read_at", time.Now()).Error; err != nil {
		zlog.Error(err.Error())
		return constants.SYSTEM_ERROR, -1
	}
	return "已读", 0
}

// The moment lock serializes interactions with post deletion. The mutation
// and its inbox entry commit together; the WebSocket hint is only best effort.
func (s *momentService) changeInteraction(ctx context.Context, moment model.Moment, actor, commentID string, add bool, mutate func(*gorm.DB) *gorm.DB) error {
	notify := false
	err := dao.GormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var id model.Moment
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id").First(&id, moment.Id).Error; err != nil {
			return err
		}
		result := mutate(tx)
		if result.Error != nil || result.RowsAffected == 0 || actor == moment.UserId {
			return result.Error
		}
		if add {
			notice := model.MomentNotification{OwnerID: moment.UserId, ActorID: actor, MomentUUID: moment.Uuid, CommentUUID: commentID}
			if err := tx.Create(&notice).Error; err != nil {
				return err
			}
		} else if err := momentNotices(tx, moment.UserId).
			Where("moment_uuid = ? AND actor_id = ? AND comment_uuid = ?", moment.Uuid, actor, commentID).
			Delete(&model.MomentNotification{}).Error; err != nil {
			return err
		}
		notify = true
		return nil
	})
	if err == nil && notify {
		hintCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 350*time.Millisecond)
		defer cancel()
		s.directory.NotifyActivity(hintCtx, moment.UserId, moment.Uuid)
	}
	return err
}
