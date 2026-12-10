package respond

type MomentLikeUserRespond struct {
	UserId   string `json:"user_id"`
	Nickname string `json:"nickname"`
}

type MomentCommentRespond struct {
	Uuid       string `json:"uuid"`
	MomentUuid string `json:"moment_uuid"`
	UserId     string `json:"user_id"`
	Nickname   string `json:"nickname"`
	Avatar     string `json:"avatar"`
	Content    string `json:"content"`
	CreatedAt  string `json:"created_at"`
}

type MomentItemRespond struct {
	Id        int64                   `json:"id"`
	Uuid      string                  `json:"uuid"`
	UserId    string                  `json:"user_id"`
	Nickname  string                  `json:"nickname"`
	Avatar    string                  `json:"avatar"`
	Content   string                  `json:"content"`
	ImageUrls []string                `json:"image_urls"`
	LikeCount int                     `json:"like_count"`
	LikedByMe bool                    `json:"liked_by_me"`
	Likes     []MomentLikeUserRespond `json:"likes"`
	Comments  []MomentCommentRespond  `json:"comments"`
	CanDelete bool                    `json:"can_delete"`
	CreatedAt string                  `json:"created_at"`
}

type ListMomentsRespond struct {
	Items        []MomentItemRespond `json:"items"`
	HasMore      bool                `json:"has_more"`
	NextBeforeId int64               `json:"next_before_id"`
}
