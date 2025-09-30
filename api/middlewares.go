package api

import (
	"context"
	"encoding/json"
	"fmt"
	"main/api/request"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/rs/zerolog/log"
)

func requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// authentication with JWT
		authHeader := r.Header.Get("Authorization")
		log.Info().Str("auth header", authHeader).Msg("")
		if len(authHeader) == 0 {
			http.Error(w, "", http.StatusUnauthorized)
			return
		}
		tokenStr := strings.Split(authHeader, "Bearer ")[1]
		log.Info().Str("token", tokenStr).Msg("auth with JWT")

		token, err := jwt.ParseWithClaims(tokenStr, &jwtclaims{}, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}

			return []byte(os.Getenv("JWT_SECRET")), nil
		})
		if err != nil {
			log.Warn().Err(err).Msg("auth error")
			http.Error(w, "", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(*jwtclaims)
		if !ok {
			log.Warn().Msg("token parse error")
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
		ctx := context.WithValue(r.Context(), jwtUserID{}, claims.UserID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func readPostComment(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var commentReq request.CommentRequest

		maxReader := http.MaxBytesReader(w, r.Body, 10*1024)
		err := json.NewDecoder(maxReader).Decode(&commentReq)
		if err != nil {
			log.Warn().Err(err).Msg("json error")
			http.Error(w, "Invalid input", http.StatusBadRequest)
			return
		}

		ctx := context.WithValue(r.Context(), commentReqKey{}, &commentReq)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
