package model

import (
	"database/sql"
	"strings"
	"time"
)

type Message struct {
	Id              int64        `gorm:"column:id;primaryKey;comment:自增id"`
	Uuid            string       `gorm:"column:uuid;uniqueIndex;type:char(20);not null;comment:消息uuid"`
	SessionId       string       `gorm:"column:session_id;index;type:char(20);not null;comment:会话uuid"`
	ConversationKey string       `gorm:"column:conversation_key;index:idx_conv_seq,priority:1;index:idx_conv_updated_seq,priority:1;type:varchar(64);not null;default:'';comment:规范会话键"`
	Seq             int64        `gorm:"column:seq;index:idx_conv_seq,priority:2;not null;default:0;comment:会话内递增序号"`
	UpdatedSeq      int64        `gorm:"column:updated_seq;index:idx_conv_updated_seq,priority:2;not null;default:0;comment:会话内变更同步序号"`
	ClientMsgId     *string      `gorm:"column:client_msg_id;uniqueIndex:idx_sender_client_msg,priority:2;type:varchar(64);comment:客户端幂等消息ID"`
	Type            int8         `gorm:"column:type;not null;comment:消息类型，0.文本，1.语音，2.文件，3.通话，4.图片"` // 通话不用存消息内容或者url
	Content         string       `gorm:"column:content;type:TEXT;comment:消息内容"`
	MentionIDs      []string     `gorm:"column:mention_ids;serializer:json;type:json"`
	Url             string       `gorm:"column:url;type:char(255);comment:消息url"`
	SendId          string       `gorm:"column:send_id;index;uniqueIndex:idx_sender_client_msg,priority:1;type:char(20);not null;comment:发送者uuid"`
	SendName        string       `gorm:"column:send_name;type:varchar(20);not null;comment:发送者昵称"`
	SendAvatar      string       `gorm:"column:send_avatar;type:varchar(255);not null;comment:发送者头像"`
	ReceiveId       string       `gorm:"column:receive_id;index;type:char(20);not null;comment:接受者uuid"`
	FileType        string       `gorm:"column:file_type;type:char(10);comment:文件类型"`
	FileName        string       `gorm:"column:file_name;type:varchar(50);comment:文件名"`
	FileSize        string       `gorm:"column:file_size;type:char(20);comment:文件大小"`
	Status          int8         `gorm:"column:status;not null;comment:状态，0.待保存，1.服务端已保存，2.已撤回"`
	CreatedAt       time.Time    `gorm:"column:created_at;not null;comment:创建时间"`
	SendAt          sql.NullTime `gorm:"column:send_at;comment:发送时间"`
	RecalledAt      sql.NullTime `gorm:"column:recalled_at;type:datetime;comment:撤回时间"`
	AVdata          string       `gorm:"column:av_data;comment:通话传递数据"`
}

func (Message) TableName() string {
	return "message"
}

// ConversationKey returns a canonical conversation identifier shared by both
// participants of a private chat or all members of a group chat.
func ConversationKey(sendID, receiveID string) string {
	if strings.HasPrefix(receiveID, "G") {
		return "G:" + receiveID
	}
	if sendID <= receiveID {
		return "P:" + sendID + ":" + receiveID
	}
	return "P:" + receiveID + ":" + sendID
}

// NormalizeClientMsgID trims and validates client_msg_id. Empty values map to
// nil so MySQL UNIQUE (send_id, client_msg_id) does not reject legacy rows.
func NormalizeClientMsgID(raw string) *string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if len(trimmed) > 64 {
		trimmed = trimmed[:64]
	}
	return &trimmed
}

// ClientMsgIDValue returns the string value of ClientMsgId or empty string.
func (m Message) ClientMsgIDValue() string {
	if m.ClientMsgId == nil {
		return ""
	}
	return *m.ClientMsgId
}
