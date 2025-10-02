package request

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

type CursorDir string

const (
	CURSOR_NEXT CursorDir = "NEXT"
	CURSOR_PREV CursorDir = "PREV"
)

type CommentCursor struct {
	Direction CursorDir `json:"direction"`

	// if the cursor contains FirstID implicity imply the client wants to read page = page - 1
	FirstID int64 `json:"firstID,omitempty"`

	// if the cursor contains lastID implicity imply the client wants to read page = page + 1
	LastID int64 `json:"lastID,omitempty"`
}
