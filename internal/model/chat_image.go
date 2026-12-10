package model

import "time"

// ChatImage tracks uploaded chat images stored outside public static mounts so
// every image download can enforce conversation membership and recall status.
type ChatImage struct {
	Id              int64     `gorm:"column:id;primaryKey;comment:自增id"`
	ImageKey        string    `gorm:"column:image_key;uniqueIndex;type:varchar(64);not null;comment:图片唯一标识"`
	UploaderId      string    `gorm:"column:uploader_id;index;type:char(20);not null;comment:上传者uuid"`
	ReceiveId       string    `gorm:"column:receive_id;index;type:char(20);not null;comment:会话接收方uuid"`
	ConversationKey string    `gorm:"column:conversation_key;index;type:varchar(64);not null;comment:规范会话键"`
	FilePath        string    `gorm:"column:file_path;type:varchar(255);not null;comment:磁盘相对路径"`
	ContentType     string    `gorm:"column:content_type;type:varchar(40);not null;comment:MIME类型"`
	FileName        string    `gorm:"column:file_name;type:varchar(50);not null;comment:原始文件名"`
	FileSize        int64     `gorm:"column:file_size;not null;comment:字节大小"`
	IsRecalled      bool      `gorm:"column:is_recalled;not null;default:false;comment:关联消息是否已撤回"`
	CreatedAt       time.Time `gorm:"column:created_at;not null;comment:上传时间"`
}

func (ChatImage) TableName() string {
	return "chat_image"
}
