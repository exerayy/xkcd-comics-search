package core

import "errors"

var (
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrUserNotFound           = errors.New("user not found")      // Для внутреннего пользования
	ErrUserAlreadyExists      = errors.New("user already exists") // Для внутреннего пользования
	ErrInvalidToken           = errors.New("invalid token")
	ErrTokenExpired           = errors.New("token expired")
	ErrInsufficientPrivileges = errors.New("insufficient privileges")
)
