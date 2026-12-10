package model

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// Moment 好友动态主表（仅本人和互为正常好友的用户可见）
type Moment struct {
	Id        int64           `gorm:"column:id;primaryKey;autoIncrement;comment:自增ID"`
	Uuid      string          `gorm:"column:uuid;uniqueIndex;type:varchar(32);not null;comment:动态唯一UUID"`
	UserId    string          `gorm:"column:user_id;index:idx_moment_user_id,priority:1;type:char(20);not null;comment:发布者UUID"`
	Content   string          `gorm:"column:content;type:TEXT;comment:动态文字内容"`
	MediaKeys json.RawMessage `gorm:"column:media_keys;type:json;comment:图片media_key列表JSON"`
	CreatedAt time.Time       `gorm:"column:created_at;type:datetime;not null;comment:发布时间"`
	DeletedAt gorm.DeletedAt  `gorm:"column:deleted_at;index;type:datetime;comment:软删除时间"`
}

func (Moment) TableName() string {
	return "moment"
}

// MomentMedia 动态图片元数据（受权限保护，不放入公开静态目录）
type MomentMedia struct {
	Id          int64     `gorm:"column:id;primaryKey;autoIncrement;comment:自增ID"`
	MediaKey    string    `gorm:"column:media_key;uniqueIndex;type:varchar(64);not null;comment:图片资源标识"`
	OwnerId     string    `gorm:"column:owner_id;index;type:char(20);not null;comment:上传者UUID"`
	MomentUuid  string    `gorm:"column:moment_uuid;index;type:varchar(32);not null;default:'';comment:绑定的动态UUID"`
	FilePath    string    `gorm:"column:file_path;type:varchar(255);not null;comment:磁盘相对路径"`
	ContentType string    `gorm:"column:content_type;type:varchar(40);not null;comment:MIME类型"`
	OrigName    string    `gorm:"column:orig_name;type:varchar(120);not null;comment:原始文件名"`
	FileSize    int64     `gorm:"column:file_size;not null;comment:字节大小"`
	CreatedAt   time.Time `gorm:"column:created_at;type:datetime;not null;comment:上传时间"`
}

func (MomentMedia) TableName() string {
	return "moment_media"
}

// MomentLike 动态点赞表（通过唯一约束 idx_moment_like_unique 防止重复点赞）
type MomentLike struct {
	Id         int64     `gorm:"column:id;primaryKey;autoIncrement;comment:自增ID"`
	MomentUuid string    `gorm:"column:moment_uuid;type:varchar(32);not null;uniqueIndex:idx_moment_like_unique,priority:1;comment:动态UUID"`
	UserId     string    `gorm:"column:user_id;type:char(20);not null;uniqueIndex:idx_moment_like_unique,priority:2;index;comment:点赞用户UUID"`
	CreatedAt  time.Time `gorm:"column:created_at;type:datetime;not null;comment:点赞时间"`
}

func (MomentLike) TableName() string {
	return "moment_like"
}

// MomentComment 动态评论表
type MomentComment struct {
	Id         int64          `gorm:"column:id;primaryKey;autoIncrement;comment:自增ID"`
	Uuid       string         `gorm:"column:uuid;uniqueIndex;type:varchar(32);not null;comment:评论UUID"`
	MomentUuid string         `gorm:"column:moment_uuid;index;type:varchar(32);not null;comment:动态UUID"`
	UserId     string         `gorm:"column:user_id;index;type:char(20);not null;comment:评论者UUID"`
	Content    string         `gorm:"column:content;type:varchar(500);not null;comment:评论内容"`
	CreatedAt  time.Time      `gorm:"column:created_at;type:datetime;not null;comment:评论时间"`
	DeletedAt  gorm.DeletedAt `gorm:"column:deleted_at;index;type:datetime;comment:删除时间"`
}

func (MomentComment) TableName() string {
	return "moment_comment"
}
