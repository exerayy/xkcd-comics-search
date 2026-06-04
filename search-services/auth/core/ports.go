//go:generate mockgen -destination=mock.go -package=core . DB,Auth

package core

import (
	"context"
)

type Auth interface {
	Login(ctx context.Context, name, password string) (string, error)
	Verify(ctx context.Context, token, requiredRole string) (*Claims, error)
	Register(ctx context.Context, name, password, role string) error
}

type DB interface {
	GetUser(ctx context.Context, name string) (UserDB, bool, error)
	CreateUser(ctx context.Context, user UserDB) error
}
