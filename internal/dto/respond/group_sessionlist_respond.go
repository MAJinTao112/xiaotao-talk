package respond

type GroupSessionListRespond struct {
	SessionId  string `json:"session_id"`
	GroupName  string `json:"group_name"`
	GroupId    string `json:"group_id"`
	Avatar     string `json:"avatar"`
	HasUnread  bool   `json:"has_unread"`
	HasMention bool   `json:"has_mention"`
}
