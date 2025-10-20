package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"main/api/request"
	"main/api/response"
	"main/db"
	"net/http"
	"strings"

	"github.com/rs/zerolog/log"
)

func ReadComment(w http.ResponseWriter, r *http.Request) {
	param := r.URL.Query()
	paramPage := strings.TrimSpace(param.Get("page"))
	// log.Info().Str("param", paramPage).Msg("")

	var models *[]db.CommentModel
	var cursor request.CommentCursor
	if len(paramPage) == 0 {
		var err error
		models, err = db.ReadAllComment()
		if err != nil {
			log.Error().Err(err).Msg("read comment error")
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	} else {
		// decode base64 string
		b, err := base64.StdEncoding.DecodeString(paramPage)
		if err != nil {
			log.Error().Err(err).Msg("base64 error")
			http.Error(w, "", http.StatusBadRequest)
			return
		}
		log.Info().Bytes("cursor json bytes", b).Msg("")

		// decode string to struct
		decoder := json.NewDecoder(bytes.NewReader(b))
		if err := decoder.Decode(&cursor); err != nil {
			log.Error().Err(err).Msg("json decode error")
			http.Error(w, "", http.StatusBadRequest)
			return
		}

		// read comment page
		if len(cursor.Direction) == 0 {
			log.Warn().Err(err).Msg("read comment error")
			http.Error(w, "id does not exists", http.StatusBadRequest)
			return
		}

		var anchorID int64
		if cursor.Direction == request.CURSOR_NEXT {
			anchorID = cursor.LastID
		} else {
			anchorID = cursor.FirstID
		}

		// id = 1 means this is an init read from client
		if anchorID != 1 {
			if ok, err := db.CommentExists(anchorID); err != nil {
				log.Error().Err(err).Msg("read comment error")
				http.Error(w, "", http.StatusInternalServerError)
				return
			} else if !ok {
				log.Warn().Err(err).Msg("read comment error")
				http.Error(w, "id does not exists", http.StatusBadRequest)
				return
			}
		}

		models, err = db.ReadCommentPage(&cursor)
		if err != nil {
			log.Error().Err(err).Msg("read comment error")
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}

	var comments = []response.ApiComment{}
	for _, model := range *models {
		comments = append(comments, model.ToApiModel())
	}

	err := json.NewEncoder(w).Encode(&comments)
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
