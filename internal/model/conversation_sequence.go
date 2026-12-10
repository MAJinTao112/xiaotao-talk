package model

type ConversationSequence struct {
	ConversationKey string `gorm:"column:conversation_key;primaryKey;type:varchar(64);comment:规范会话键"`
	LastSeq         int64  `gorm:"column:last_seq;not null;default:0;comment:最新消息序号"`
}

func (ConversationSequence) TableName() string {
	return "conversation_sequence"
}
