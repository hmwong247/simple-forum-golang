package api

import (
	"encoding/json"
	"main/db"
	"net/http"

	"github.com/rs/zerolog/log"
)

func ReadComment(w http.ResponseWriter, r *http.Request) {
	cmModels, err := db.ReadAllComment()
	if err != nil {
		log.Error().Err(err).Msg("read comment error")
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
	err = json.NewEncoder(w).Encode(&cmModels)
	if err != nil {
		log.Error().Err(err).Msg("json encode error")
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
}

func PostComment(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(jwtUserID{}).(int64)
	commentReq := r.Context().Value(commentReqKey{}).(*db.CommentRequest)
	if commentReq.ReqType != db.POST {
		http.Error(w, "", http.StatusMethodNotAllowed)
		return
	}
	if ok, err := db.UsersIDExists(userID); err != nil {
		log.Error().Err(err).Msg("post comment error")
		http.Error(w, "", http.StatusInternalServerError)
		return
	} else if !ok {
		http.Error(w, "user does not exists", http.StatusBadRequest)
		return
	} else {
		commentReq.UserID = userID
		err := db.CreateComment(commentReq)
		if err != nil {
			log.Error().Err(err).Msg("post comment error")
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		w.Write([]byte("ok"))
	}
}
