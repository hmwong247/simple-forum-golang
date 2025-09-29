package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/bwmarrin/snowflake"
	_ "github.com/lib/pq"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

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

	// read
	COMMENTS_QUERY_ALL = `SELECT * FROM COMMENTS;`

	// update

	// delete
)

func createUserTable() error {
	query := `CREATE TABLE IF NOT EXISTS Users (
	id bigint PRIMARY KEY,
	username varchar(128) UNIQUE NOT NULL,
	passhash varchar(100) NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now()
	);`

	_, err := db.Exec(query)
	return err
}

func createCommentsTable() error {
	query := `CREATE TABLE IF NOT EXISTS Comments (
	id bigint PRIMARY KEY,
	created_at timestamptz NOT NULL,
	modified_at timestamptz,
	user_id bigint NOT NULL REFERENCES Users(id) ON DELETE CASCADE,
	content text NOT NULL,
	reply_id bigint REFERENCES Comments(id)
	);`

	_, err := db.Exec(query)
	return err
}

var (
	db   *sql.DB = nil
	once sync.Once

	sfNode map[TABLE_NAME]*snowflake.Node = make(map[TABLE_NAME]*snowflake.Node)
)

func init() {
	db = getDB()
	if err := db.Ping(); err != nil {
		log.Error().Err(err).Msg("")
	}
	if err := createUserTable(); err != nil {
		log.Error().Err(err).Msg("")
		panic(err)
	}
	if node, err := snowflake.NewNode(int64(USERS)); err != nil {
		log.Error().Err(err).Msg("")
		panic(err)
	} else {
		sfNode[USERS] = node
	}
	if err := createCommentsTable(); err != nil {
		log.Error().Err(err).Msg("")
		panic(err)
	}
	if node, err := snowflake.NewNode(int64(COMMENTS)); err != nil {
		log.Error().Err(err).Msg("")
		panic(err)
	} else {
		sfNode[COMMENTS] = node
	}
}

func getDB() *sql.DB {
	once.Do(func() {
		var err error = nil
		if db == nil {
			host := os.Getenv("POSTGRES_HOST")
			user := os.Getenv("POSTGRES_USER")
			password := os.Getenv("POSTGRES_PASSWORD")
			dbname := os.Getenv("POSTGRES_DB")
			sslmode := os.Getenv("POSTGRES_SSL")
			connStr := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=%s", host, user, password, dbname, sslmode)
			db, err = sql.Open("postgres", connStr)
			if err != nil {
				panic(err)
			}
		}
	})
	return db
}

// Exposed
// ___
func newSnowflakeID(key TABLE_NAME) (int64, error) {
	if node, exists := sfNode[key]; !exists {
		return 0, fmt.Errorf("Snowflake node does not exists: %v", key)
	} else {
		return int64(node.Generate()), nil
	}
}

func CreateUser(req *AccountRequest) error {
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
	var userModel UserModel
	query := USERS_QUERY_ALL_ID
	row := db.QueryRow(query, id)
	err := userModel.MaptoModel(row)

	return &userModel, err
}

func GetUserModelByName(req *AccountRequest) (*UserModel, error) {
	var userModel UserModel
	query := USERS_QUERY_ALL_NAME
	row := db.QueryRow(query, req.Username)
	err := userModel.MaptoModel(row)

	return &userModel, err
}

func UpdateUserPasshash(req *AccountRequest) error {

	return nil
}

func UsersnameExists(username string) (bool, error) {
	query := USERS_QUERY_NAME_EXISTS
	row := db.QueryRow(query, username)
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
