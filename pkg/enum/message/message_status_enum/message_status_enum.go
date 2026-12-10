package message_status_enum

const (
	// Unsent 表示消息尚未落库确认。
	Unsent = iota
	// Saved 表示消息已被服务端持久化保存（不代表对方已读）。
	Saved
	// Recalled 表示消息已被发送者在有效期内撤回。
	Recalled
	// Sent 保留兼容别名，语义等同于 Saved（服务端已保存，不代表对方已读）。
	Sent = Saved
)
