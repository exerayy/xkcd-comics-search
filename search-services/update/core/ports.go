//go:generate mockgen -destination=mock.go -package=core . Updater,EventPublisher,DB,XKCD,Words

package core

import (
	"context"
)

type Updater interface {
	Update(context.Context) error
	Stats(context.Context) (ServiceStats, error)
	Status(context.Context) ServiceStatus
	Drop(context.Context) error
}

type EventPublisher interface {
	PublishUpdatedEvent() error
	PublishResetEvent() error
	Flush() error
	Close()
}

type DB interface {
	Save(context.Context, Comics) error
	Stats(context.Context) (DBStats, error)
	Drop(context.Context) error
	IDsSorted(context.Context) ([]int, error)
}

type XKCD interface {
	Get(context.Context, int) (XKCDInfo, error)
	LastID(context.Context) (int, error)
}

type Words interface {
	Norm(ctx context.Context, phrase string) ([]string, error)
}
