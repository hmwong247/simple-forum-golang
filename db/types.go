package db

import (
	"time"

	"github.com/google/uuid"
)

type UserModel struct {
	ID        uuid.UUID
	Username  string
	CreatedAt time.Time
}

type AccountRequest struct {
	Username string `json:"username"`
	Passwd   string `json:"passwd"`
}
