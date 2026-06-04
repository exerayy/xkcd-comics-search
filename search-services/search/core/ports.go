//go:generate mockgen -destination=mock.go -package=core . DB,Words,Searcher

package core

import (
	"context"

	"github.com/nats-io/nats.go"
)

type Searcher interface {
	Search(ctx context.Context, phrase string, limit int64) ([]Comic, error)
	ISearch(ctx context.Context, phrase string, limit int64) ([]Comic, error)

	AddToFavorites(ctx context.Context, userName string, comicID int64) error
	RemoveFromFavorites(ctx context.Context, userName string, comicID int64) error
	GetFavorites(ctx context.Context, userName string) ([]Comic, error)
}

type DB interface {
	SelectByWords(ctx context.Context, searchWords []string, limit int64, all bool) ([]Comic, error)
	SelectComicsIndexData(ctx context.Context) (map[string][]int64, map[int64]int64, error)
	SelectComicsByIDsPreserveOrder(ctx context.Context, ids []int64) ([]Comic, error)

	AddFavorite(ctx context.Context, userName string, comicID int64) error
	RemoveFavorite(ctx context.Context, userName string, comicID int64) error
	GetFavorites(ctx context.Context, userName string) ([]Comic, error)
}

type Subscriber interface {
	SubscribeChan(ctx context.Context) (chan *nats.Msg, error)
	Close()
}

type Words interface {
	Norm(ctx context.Context, phrase string) ([]string, error)
}

type Index interface {
	BuildIndex(ctx context.Context) error
	ClearIndex(ctx context.Context) error
}
