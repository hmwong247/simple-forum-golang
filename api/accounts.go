package api

import (
	"encoding/json"
	"fmt"
	"main/db"
	"net/http"
	"strings"

	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

func handleAccounts(w http.ResponseWriter, r *http.Request) {

}

func Register(w http.ResponseWriter, r *http.Request) {
	var createUserReq db.AccountRequest
	err := json.NewDecoder(r.Body).Decode(&createUserReq)
	if err != nil {
		http.Error(w, "json decode error", http.StatusInternalServerError)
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
	var accountReq db.AccountRequest
	err := json.NewDecoder(r.Body).Decode(&accountReq)
	if err != nil {
		log.Error().Err(err).Msg("delete account error")
		http.Error(w, "json decode error", http.StatusInternalServerError)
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
		log.Error().Err(err).Msg("login error")
		http.Error(w, "json decode error", http.StatusInternalServerError)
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
		passhash, err := db.GetUserPasshash(&accountReq)
		if err != nil {
			log.Error().Err(err).Msg("")
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(passhash), []byte(accountReq.Passwd)); err == nil {
			str := fmt.Sprintf("welcome, %s", username)
			w.Write([]byte(str))
		} else {
			http.Error(w, "user does not exists or incorrect password", http.StatusBadRequest)
			return
		}
	}
}
