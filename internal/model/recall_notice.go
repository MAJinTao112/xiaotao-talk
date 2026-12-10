package model

import "time"

// RecallNotice is persisted in the same transaction as the message tombstone.
// It contains routing information only, never the original message body.
type RecallNotice struct {
	MessageUUID   string    `gorm:"column:message_uuid;primaryKey;type:char(20)"`
	UpdatedSeq    int64     `gorm:"primaryKey;autoIncrement:false"`
	SendID        string    `gorm:"type:char(20);not null"`
	ReceiveID     string    `gorm:"type:char(20);not null"`
	Attempts      uint      `gorm:"not null;default:0"`
	NextAttemptAt time.Time `gorm:"not null;index"`
}

func (RecallNotice) TableName() string { return "recall_notice" }
