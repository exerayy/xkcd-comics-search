package initiator

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/exerayy/xkcd-comics-search/search-services/search/core"
)

type IndexInitiator struct {
	log      *slog.Logger
	service  core.Index
	interval time.Duration
	stopCh   chan struct{}
}

func NewIndexInitiator(logger *slog.Logger, service core.Index, interval time.Duration) *IndexInitiator {
	return &IndexInitiator{
		log:      logger,
		service:  service,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

func (i *IndexInitiator) Start(ctx context.Context) error {
	i.log.Info("starting index initiator", "interval", i.interval)
	i.log.Info("building index immediately on start")
	if err := i.service.BuildIndex(ctx); err != nil {
		i.log.Error("failed to build index on start", "error", err)
		return fmt.Errorf("failed to build index on start: %w", err)
	}

	go i.run(ctx)
	return nil
}

func (i *IndexInitiator) run(ctx context.Context) {
	ticker := time.NewTicker(i.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			i.log.Info("rebuilding index by timer")
			if err := i.service.BuildIndex(ctx); err != nil {
				i.log.Error("failed to rebuild index", "error", err)
			}
		case <-i.stopCh:
			i.log.Info("index initiator stopped")
			return
		case <-ctx.Done():
			i.log.Info("context cancelled, stopping initiator", "error", ctx.Err())
			return
		}
	}
}

func (i *IndexInitiator) Stop() {
	i.log.Info("stopping index initiator")
	close(i.stopCh)
}
