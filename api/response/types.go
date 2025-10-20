package response

import "time"

type ApiComment struct {
	ID         int64      `json:"id"`
	CreatedAt  time.Time  `json:"created_at"`
	ModifiedAt *time.Time `json:"modified_at,omitempty"`
	UserID     int64      `json:"user_id"`
	Content    string     `json:"content"`
	ReplyID    *int64     `json:"reply_id,omitempty"`
	Username   string     `json:"username"`
}
