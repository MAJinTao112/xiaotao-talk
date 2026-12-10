package request

type GetGroupMessageListRequest struct {
	GroupId  string `json:"group_id"`
	AfterSeq int64  `json:"after_seq,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}
