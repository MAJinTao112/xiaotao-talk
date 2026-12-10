package request

type RecallMessageRequest struct {
	UserId      string `json:"user_id,omitempty"`
	MessageUuid string `json:"message_uuid"`
}
