package api

import "github.com/golang-jwt/jwt/v5"

type jwtUserID struct{}

type jwtclaims struct {
	jwt.RegisteredClaims
	UserID int64 `json:"userID"`
}
