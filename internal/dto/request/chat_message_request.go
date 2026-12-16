package request

type ChatMessageRequest struct {
	Action      string   `json:"action,omitempty"`
	MessageUuid string   `json:"message_uuid,omitempty"`
	UpdatedSeq  int64    `json:"updated_seq,omitempty"`
	SessionId   string   `json:"session_id"`
	ClientMsgId string   `json:"client_msg_id,omitempty"`
	Type        int8     `json:"type"`
	Content     string   `json:"content"`
	MentionIDs  []string `json:"mention_ids,omitempty"`
	Url         string   `json:"url"`
	SendId      string   `json:"send_id"`
	SendName    string   `json:"send_name"`
	SendAvatar  string   `json:"send_avatar"`
	ReceiveId   string   `json:"receive_id"`
	FileSize    string   `json:"file_size"`
	FileType    string   `json:"file_type"`
	FileName    string   `json:"file_name"`
	AVdata      string   `json:"av_data"`
}
