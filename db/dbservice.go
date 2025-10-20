package db

import (
	"database/sql"
	"errors"
	"fmt"
	"main/api/request"
	"os"
	"sync"

	"github.com/bwmarrin/snowflake"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

// table schema
const (
	TABLE_USERS = `CREATE TABLE IF NOT EXISTS Users (
	id bigint PRIMARY KEY,
	username varchar(128) UNIQUE NOT NULL,
	passhash varchar(100) NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now()
	);`

	TABLE_COMMENTS = `CREATE TABLE IF NOT EXISTS Comments (
	id bigint PRIMARY KEY,
	created_at timestamptz NOT NULL DEFAULT now(),
	modified_at timestamptz,
	user_id bigint NOT NULL REFERENCES Users(id) ON DELETE CASCADE,
	content text NOT NULL,
	reply_id bigint REFERENCES Comments(id)
	);`
)

// SQL query
const (
	// table: Users
	// create
	USERS_INSERT_NEW = `INSERT INTO Users(id, username, passhash) VALUES ($1, $2, $3);`

	// read
	USERS_QUERY_ID_EXISTS   = `SELECT id FROM Users WHERE id = $1;`
	USERS_QUERY_NAME_EXISTS = `SELECT username FROM Users WHERE username = $1;`
	USERS_QUERY_ALL_ID      = `SELECT * FROM Users WHERE id = $1;`
	USERS_QUERY_ALL_NAME    = `SELECT * FROM Users WHERE username = $1;`

	// update

	// delete
	USERS_DELETE_ACCOUNT = `DELETE FROM Users WHERE id = $1;`

	// table: Comments
	// create
	COMMENTS_INSERT_NEW = `INSERT INTO Comments(id, user_id, content, reply_id) VALUES (:id, :user_id, :content, :reply_id);`

	// read
	COMMENTS_QUERY_ID_EXISTS = `SELECT id FROM Comments WHERE id = $1;`
	COMMENTS_QUERY_ALL       = `SELECT comments.*, users.username FROM comments INNER JOIN users ON comments.user_id = users.id ORDER BY comments.id;`
	COMMENTS_QUERY_NEXT_PAGE = `SELECT comments.*, users.username FROM comments INNER JOIN users ON comments.user_id = users.id WHERE comments.id > $1 ORDER BY comments.id LIMIT $2;`
	COMMENTS_QUERY_PREV_PAGE = `SELECT comments.*, users.username FROM comments INNER JOIN users ON comments.user_id = users.id WHERE comments.id > (SELECT id FROM Comments WHERE id < $1 ORDER BY id DESC LIMIT 1 OFFSET $2) ORDER BY comments.id LIMIT $2;`

	// update
	// COMMENTS_UDPATE_CONTENT = ``

	// delete

)

// db const
const (
	PAGINATION_SIZE = 3
)

var (
	db   *sqlx.DB = nil
	once sync.Once

	sfNode map[TableKey]*snowflake.Node = make(map[TableKey]*snowflake.Node)
)

func init() {
	db = getDB()
	if err := db.Ping(); err != nil {
		log.Error().Err(err).Msg("")
	}
	db.MustExec(TABLE_USERS + TABLE_COMMENTS)
	if node, err := snowflake.NewNode(int64(USERS)); err != nil {
		log.Error().Err(err).Msg("")
		panic(err)
	} else {
		sfNode[USERS] = node
	}
	if node, err := snowflake.NewNode(int64(COMMENTS)); err != nil {
		log.Error().Err(err).Msg("")
		panic(err)
	} else {
		sfNode[COMMENTS] = node
	}
}

func getDB() *sqlx.DB {
	once.Do(func() {
		var err error = nil
		if db == nil {
			host := os.Getenv("POSTGRES_HOST")
			user := os.Getenv("POSTGRES_USER")
			password := os.Getenv("POSTGRES_PASSWORD")
			dbname := os.Getenv("POSTGRES_DB")
			sslmode := os.Getenv("POSTGRES_SSL")
			connStr := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=%s", host, user, password, dbname, sslmode)
			db, err = sqlx.Open("postgres", connStr)
			if err != nil {
				panic(err)
			}
		}
	})
	return db
}

// Exposed
// ___
func newSnowflakeID(key TableKey) (int64, error) {
	if node, exists := sfNode[key]; !exists {
		return 0, fmt.Errorf("Snowflake node does not exists: %v", key)
	} else {
		return int64(node.Generate()), nil
	}
}

func CreateUser(req *request.AccountRequest) error {
	passhash, err := bcrypt.GenerateFromPassword([]byte(req.Passwd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	id, err := newSnowflakeID(USERS)
	if err != nil {
		return err
	}
	query := USERS_INSERT_NEW
	_, err = db.Exec(query, id, req.Username, passhash)
	if err != nil {
		return err
	}

	return nil
}

func DeleteUser(userID int64) error {
	query := USERS_DELETE_ACCOUNT
	_, err := db.Exec(query, userID)
	if err != nil {
		return err
	}

	return nil
}

func GetUserModelByID(id int64) (*UserModel, error) {
	var model UserModel
	query := USERS_QUERY_ALL_ID
	row := db.QueryRowx(query, id)
	err := row.StructScan(&model)

	return &model, err
}

func GetUserModelByName(req *request.AccountRequest) (*UserModel, error) {
	var model UserModel
	query := USERS_QUERY_ALL_NAME
	row := db.QueryRowx(query, req.Username)
	err := row.StructScan(&model)

	return &model, err
}

func UpdateUserPasshash(req *request.AccountRequest) error {

	return nil
}

func UsersnameExists(username string) (bool, error) {
	query := USERS_QUERY_NAME_EXISTS
	row := db.QueryRowx(query, username)
	var scannedUsername string
	if err := row.Scan(&scannedUsername); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	log.Info().Str("username", scannedUsername).Msg("user found")

	return true, nil
}

func UsersIDExists(userID int64) (bool, error) {
	query := USERS_QUERY_ID_EXISTS
	row := db.QueryRow(query, userID)
	var scannedID int64
	if err := row.Scan(&scannedID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	log.Info().Int64("userID", scannedID).Msg("user found")

	return true, nil
}

func CreateComment(req *request.CommentRequest) error {
	id, err := newSnowflakeID(COMMENTS)
	if err != nil {
		return err
	}
	var replyID sql.NullInt64
	if req.ReplyID != 0 {
		replyID.Int64 = req.ReplyID
		replyID.Valid = true
	} else {
		replyID.Valid = false
	}
	model := CommentModel{
		ID:      id,
		UserID:  req.UserID,
		Content: req.Content,
		ReplyID: &replyID,
	}
	log.Info().Any("replyID", model.ReplyID).Msg("db createcomment")
	_, err = db.NamedExec(COMMENTS_INSERT_NEW, model)
	if err != nil {
		return err
	}

	return nil
}

func ReadAllComment() (*[]CommentModel, error) {
	var models []CommentModel
	err := db.Select(&models, COMMENTS_QUERY_ALL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &[]CommentModel{}, nil
		}
		return &[]CommentModel{}, err
	}

	return &models, nil
}

func readCommentNextPage(lastID int64) (*[]CommentModel, error) {
	var models []CommentModel
	err := db.Select(&models, COMMENTS_QUERY_NEXT_PAGE, lastID, PAGINATION_SIZE)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &[]CommentModel{}, nil
		}
		return &[]CommentModel{}, err
	}

	return &models, nil
}

func readCommentPrevPage(firstID int64) (*[]CommentModel, error) {
	var models []CommentModel
	err := db.Select(&models, COMMENTS_QUERY_PREV_PAGE, firstID, PAGINATION_SIZE)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &[]CommentModel{}, nil
		}
		return &[]CommentModel{}, err
	}

	return &models, nil
}

func ReadCommentPage(cursor *request.CommentCursor) (*[]CommentModel, error) {
	if cursor.Direction == request.CURSOR_NEXT {
		return readCommentNextPage(cursor.LastID)
	} else {
		return readCommentPrevPage(cursor.FirstID)
	}
}

func CommentExists(id int64) (bool, error) {
	row := db.QueryRowx(COMMENTS_QUERY_ID_EXISTS, id)
	var _id int64
	if err := row.Scan(&_id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}
