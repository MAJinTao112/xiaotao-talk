package request

type MarkReadRequest struct {
	UserId   string `json:"user_id,omitempty"`
	TargetId string `json:"target_id"`
	ReadSeq  int64  `json:"read_seq"`
}
