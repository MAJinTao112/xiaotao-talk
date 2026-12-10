package model

import "time"

// ConversationReadState records each user's monotonic read watermark per
// canonical conversation key, strictly separate from disconnect catch-up cursors.
type ConversationReadState struct {
	UserId          string    `gorm:"column:user_id;primaryKey;type:char(20);not null;comment:用户uuid"`
	ConversationKey string    `gorm:"column:conversation_key;primaryKey;type:varchar(64);not null;comment:规范会话键"`
	LastReadSeq     int64     `gorm:"column:last_read_seq;not null;default:0;comment:已读最大消息seq"`
	UpdatedAt       time.Time `gorm:"column:updated_at;not null;comment:更新时间"`
}

func (ConversationReadState) TableName() string {
	return "conversation_read_state"
}
