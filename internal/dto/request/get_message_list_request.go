package request

type GetMessageListRequest struct {
	UserOneId string `json:"user_one_id"`
	UserTwoId string `json:"user_two_id"`
	AfterSeq  int64  `json:"after_seq,omitempty"`
	Limit     int    `json:"limit,omitempty"`
}
