package api

import (
	"encoding/json"
	"errors"
	"io"
	"main/db"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func Register(w http.ResponseWriter, r *http.Request) {
	var createUserReq db.AccountRequest
	err := json.NewDecoder(r.Body).Decode(&createUserReq)
	if err != nil {
		if errors.Is(err, io.EOF) {
			http.Error(w, "empty input", http.StatusBadRequest)
		} else {
			log.Error().Err(err).Msg("login error")
			http.Error(w, "json decode error", http.StatusInternalServerError)
		}
		return
	}

	username := strings.TrimSpace(createUserReq.Username)
	if len(username) == 0 {
		http.Error(w, username, http.StatusBadRequest)
		return
	}
	passwd := createUserReq.Passwd
	if len(passwd) == 0 {
		http.Error(w, passwd, http.StatusBadRequest)
		return
	}

	// find if user ok
	if ok, err := db.UsersExists(username); err != nil {
		log.Error().Err(err).Msg("register error")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else if ok {
		http.Error(w, "user exists", http.StatusBadRequest)
		return
	} else if !ok {
		// generate passwd hash
		err = db.CreateUser(&createUserReq)
		if err != nil {
			log.Error().Err(err).Msg("Failed to create user account")
		}

		// respond ok
		w.Write([]byte("ok"))
	}
}

func DeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(jwtUserID{}).(int64)
	log.Info().Int64("userID", userID).Msg("")
	var accountReq db.AccountRequest
	err := json.NewDecoder(r.Body).Decode(&accountReq)
	if err != nil {
		if errors.Is(err, io.EOF) {
			http.Error(w, "empty input", http.StatusBadRequest)
		} else {
			log.Error().Err(err).Msg("delete account error")
			http.Error(w, "json decode error", http.StatusInternalServerError)
		}
		return
	}

	username := strings.TrimSpace(accountReq.Username)
	if len(username) == 0 {
		http.Error(w, username, http.StatusBadRequest)
		return
	}
	passwd := accountReq.Passwd
	if len(passwd) == 0 {
		http.Error(w, passwd, http.StatusBadRequest)
		return
	}

	if ok, err := db.UsersExists(accountReq.Username); err != nil {
		log.Error().Err(err).Msg("")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else if !ok {
		http.Error(w, "user does not exists", http.StatusBadRequest)
		return
	} else if ok {
		err := db.DeleteUser(&accountReq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func Login(w http.ResponseWriter, r *http.Request) {
	var accountReq db.AccountRequest
	err := json.NewDecoder(r.Body).Decode(&accountReq)
	if err != nil {
		if errors.Is(err, io.EOF) {
			http.Error(w, "empty input", http.StatusBadRequest)
		} else {
			log.Error().Err(err).Msg("login error")
			http.Error(w, "json decode error", http.StatusInternalServerError)
		}
		return
	}

	username := strings.TrimSpace(accountReq.Username)
	if len(username) == 0 {
		http.Error(w, username, http.StatusBadRequest)
		return
	}
	passwd := accountReq.Passwd
	if len(passwd) == 0 {
		http.Error(w, passwd, http.StatusBadRequest)
		return
	}
	if ok, err := db.UsersExists(accountReq.Username); err != nil {
		log.Error().Err(err).Msg("")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else if !ok {
		http.Error(w, "user does not exists or incorrect password", http.StatusBadRequest)
		return
	} else if ok {
		userModel, err := db.GetUserModelByName(&accountReq)
		if err != nil {
			log.Error().Err(err).Msg("")
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(userModel.Passhash), []byte(accountReq.Passwd)); err != nil {
			http.Error(w, "user does not exists or incorrect password", http.StatusBadRequest)
			return
		}

		// str := fmt.Sprintf("welcome, %s, id: %v", username, userModel.ID)
		// w.Write([]byte(str))
		jwt, err := GenerateJWT(userModel.ID)
		if err != nil {
			log.Error().Err(err).Msg("jwt error")
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write([]byte(jwt))
	}
}

func GenerateJWT(userID int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtclaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
		UserID: userID,
	})

	tokenStr, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return "", err
	}

	return tokenStr, nil
}
