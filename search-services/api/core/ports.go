package core

import (
	"context"
)

type Normalizer interface {
	Norm(context.Context, string) ([]string, error)
}

type Pinger interface {
	Ping(context.Context) error
}

type Updater interface {
	Update(context.Context) error
	Stats(context.Context) (UpdateStats, error)
	Status(context.Context) (UpdateStatus, error)
	Drop(context.Context) error
}

type Searcher interface {
	Search(context.Context, string, int64) ([]Comics, error)
	SearchIndex(context.Context, string, int64) ([]Comics, error)

	AddToFavorites(ctx context.Context, userName string, comicID int64) error
	RemoveFromFavorites(ctx context.Context, userName string, comicID int64) error
	GetFavorites(ctx context.Context, userName string) ([]Comics, error)
}

type TokenVerifier interface {
	Verify(ctx context.Context, token string, requiredRole Role) (Claims, error)
}

type Authenticator interface {
	Login(ctx context.Context, user, password string) (string, error)
	Register(ctx context.Context, user, password string, role Role) error
}
