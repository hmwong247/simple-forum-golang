package db

import (
	"database/sql"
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
	ID         int64         `db:"id" json:"id"`
	CreatedAt  time.Time     `db:"created_at" json:"created_at"`
	ModifiedAt sql.NullTime  `db:"modified_at" json:"modified_at,omitempty"`
	UserID     int64         `db:"user_id" json:"user_id"`
	Content    string        `db:"content" json:"content"`
	ReplyID    sql.NullInt64 `db:"reply_id" json:"reply_id,omitempty"`
}

type AccountRequest struct {
	Username string `json:"username"`
	Passwd   string `json:"passwd"`
}

type RequestType string

const (
	GET    RequestType = `GET`
	POST   RequestType = `POST`
	PUT    RequestType = `PUT`
	DELETE RequestType = `DELETE`
)

type CommentRequest struct {
	ReqType RequestType `json:"reqType"`
	ID      int64       `json:"id,omitempty"`
	UserID  int64       `json:"userID"`
	Content string      `json:"content,omitempty"`
	ReplyID int64       `json:"replyID,omitempty"`
}
