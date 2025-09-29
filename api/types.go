package api

import "github.com/golang-jwt/jwt/v5"

// context key for readPostComment
type commentReqKey struct{}

// context key for requireAuth
type jwtUserID struct{}

type jwtclaims struct {
	jwt.RegisteredClaims
	UserID int64 `json:"userID"`
}
