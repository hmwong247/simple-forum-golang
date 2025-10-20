package db

import (
	"database/sql"
	"main/api/response"
	"time"
)

type TableKey int

const (
	USERS TableKey = iota
	COMMENTS
)

type UserModel struct {
	ID        int64     `db:"id" json:"id"`
	Username  string    `db:"username" json:"username"`
	Passhash  string    `db:"passhash" json:"-"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type CommentModel struct {
	ID         int64          `db:"id" json:"id"`
	CreatedAt  time.Time      `db:"created_at" json:"created_at"`
	ModifiedAt *sql.NullTime  `db:"modified_at" json:"modified_at,omitempty"`
	UserID     int64          `db:"user_id" json:"user_id"`
	Content    string         `db:"content" json:"content"`
	ReplyID    *sql.NullInt64 `db:"reply_id" json:"reply_id,omitempty"`
	Username   string         `db:"username" json:"username"`
}

func (model *CommentModel) ToApiModel() response.ApiComment {
	var modifiedAt *time.Time = nil
	var replyID *int64 = nil
	if model.ModifiedAt != nil && model.ModifiedAt.Valid {
		modifiedAt = &model.ModifiedAt.Time
	}
	if model.ReplyID != nil && model.ReplyID.Valid {
		replyID = &model.ReplyID.Int64
	}
	return response.ApiComment{
		ID:         model.ID,
		CreatedAt:  model.CreatedAt,
		ModifiedAt: modifiedAt,
		UserID:     model.UserID,
		Content:    model.Content,
		ReplyID:    replyID,
		Username:   model.Username,
	}
}
