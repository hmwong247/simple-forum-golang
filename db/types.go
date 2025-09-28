package db

import (
	"database/sql"
	"time"
)

type TABLE_NAME int

const (
	USERS TABLE_NAME = iota
	COMMENTS
)

type UserModel struct {
	ID        int64
	Username  string
	Passhash  string
	CreatedAt time.Time
}

func (model *UserModel) MaptoModel(row *sql.Row) error {
	err := row.Scan(
		&model.ID,
		&model.Username,
		&model.Passhash,
		&model.CreatedAt,
	)
	if err != nil {
		return err
	}

	return nil
}

type AccountRequest struct {
	Username string `json:"username"`
	Passwd   string `json:"passwd"`
}
