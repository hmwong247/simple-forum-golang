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
