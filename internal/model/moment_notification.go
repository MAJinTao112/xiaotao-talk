package model

import "time"

// MomentNotification stores a durable recipient-specific inbox item.
// A blank CommentUUID represents a like; each comment has its own item.
type MomentNotification struct {
	ID          int64      `gorm:"primaryKey;autoIncrement"`
	OwnerID     string     `gorm:"type:char(20);not null;index;index:idx_moment_notice_unread,priority:1"`
	ActorID     string     `gorm:"type:char(20);not null;uniqueIndex:idx_moment_notice_event,priority:2"`
	MomentUUID  string     `gorm:"type:varchar(32);not null;uniqueIndex:idx_moment_notice_event,priority:1"`
	CommentUUID string     `gorm:"type:varchar(32);not null;default:'';uniqueIndex:idx_moment_notice_event,priority:3"`
	CreatedAt   time.Time  `gorm:"not null"`
	ReadAt      *time.Time `gorm:"index:idx_moment_notice_unread,priority:2"`
}

func (MomentNotification) TableName() string { return "moment_notification" }
