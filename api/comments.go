package api

import (
	"encoding/json"
	"main/api/request"
	"main/api/response"
	"main/db"
	"net/http"

	"github.com/rs/zerolog/log"
)

func ReadComment(w http.ResponseWriter, r *http.Request) {
	models, err := db.ReadAllComment()
	if err != nil {
		log.Error().Err(err).Msg("read comment error")
		http.Error(w, "", http.StatusInternalServerError)
		return
	}

	var comments = []response.ApiComment{}
	for _, model := range *models {
		comments = append(comments, model.ToApiModel())
	}

	err = json.NewEncoder(w).Encode(&comments)
	if err != nil {
		log.Error().Err(err).Msg("json encode error")
		http.Error(w, "", http.StatusInternalServerError)
		return
	}
}

func PostComment(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(jwtUserID{}).(int64)
	commentReq := r.Context().Value(commentReqKey{}).(*request.CommentRequest)
	if commentReq.ReqType != request.POST {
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
		if commentReq.ReplyID != 0 {
			if ok, err := db.CommentExists(commentReq.ReplyID); err != nil {
				log.Error().Err(err).Msg("post comment error 1")
				http.Error(w, "", http.StatusInternalServerError)
				return
			} else if !ok {
				http.Error(w, "reply_id does not exists", http.StatusBadRequest)
				return
			}
		}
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
