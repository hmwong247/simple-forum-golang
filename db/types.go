package db

import (
	"time"
)

type TABLE_KEY int

const (
	USERS TABLE_KEY = iota
	COMMENTS
)

type UserModel struct {
	ID        int64     `db:"id" json:"id"`
	Username  string    `db:"username" json:"username"`
	Passhash  string    `db:"passhash" json:"-"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type CommentModel struct {
	ID         int64     `db:"id" json:"id"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
	ModifiedAt time.Time `db:"modified_at" json:"modified_at,omitempty"`
	UserID     int64     `db:"user_id" json:"user_id"`
	Content    string    `db:"content" json:"content"`
	ReplyID    int64     `db:"reply_id" json:"reply_id,omitempty"`
}

type AccountRequest struct {
	Username string `json:"username"`
	Passwd   string `json:"passwd"`
}
