package request

type CreateMomentRequest struct {
	UserId    string   `json:"user_id"`
	Content   string   `json:"content"`
	MediaKeys []string `json:"media_keys"`
}

type ListMomentsRequest struct {
	UserId   string `json:"user_id"`
	BeforeId int64  `json:"before_id"`
	Limit    int    `json:"limit"`
}

type MomentDetailRequest struct {
	UserId     string `json:"user_id"`
	MomentUuid string `json:"moment_uuid"`
}

type ToggleMomentLikeRequest struct {
	UserId     string `json:"user_id"`
	MomentUuid string `json:"moment_uuid"`
	Action     string `json:"action"` // "like" | "unlike"
}

type CommentMomentRequest struct {
	UserId     string `json:"user_id"`
	MomentUuid string `json:"moment_uuid"`
	Content    string `json:"content"`
}

type DeleteMomentRequest struct {
	UserId     string `json:"user_id"`
	MomentUuid string `json:"moment_uuid"`
}
