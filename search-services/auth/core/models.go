package core

import "github.com/golang-jwt/jwt/v5"

const (
	AdminRole = "superuser" // token subject
	UserRole  = "user"      // token subject
)

// Claims
// - Name - имя пользователя
// - jwt.RegisteredClaims Subject - содержит роль пользователя
type Claims struct {
	Name string
	jwt.RegisteredClaims
}

type UserDB struct {
	Name           string
	HashedPassword string
	Role           string
}
