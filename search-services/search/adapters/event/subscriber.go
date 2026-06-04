package event

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/exerayy/xkcd-comics-search/search-services/search/core"
	"github.com/nats-io/nats.go"
)

type Subscriber struct {
	log     *slog.Logger
	service core.Index
	natsSub core.Subscriber
	stopCh  chan struct{}
}

func NewSubscriber(log *slog.Logger, service core.Index, natsSub core.Subscriber) *Subscriber {
	return &Subscriber{
		log:     log,
		service: service,
		natsSub: natsSub,
		stopCh:  make(chan struct{}),
	}
}

func (s *Subscriber) Start(ctx context.Context) error {
	s.log.Info("starting event subscriber")
	ch, err := s.natsSub.SubscribeChan(ctx)
	if err != nil {
		s.log.Error("failed to subscribe to event", "error", err)
		return fmt.Errorf("failed to subscribe to event: %w", err)
	}

	go s.run(ctx, ch)
	return nil
}

func (s *Subscriber) run(ctx context.Context, ch <-chan *nats.Msg) {
	for {
		select {
		case msg := <-ch:
			switch msg.Subject {
			case core.SubjectUpdated:
				if err := s.service.BuildIndex(ctx); err != nil {
					s.log.Error("failed to build index", "error", err)
					continue
				}
				s.log.Info("build index success by subscriber")

			case core.SubjectReset:
				if err := s.service.ClearIndex(ctx); err != nil {
					s.log.Error("failed to clear index", "error", err)
					continue
				}
				s.log.Info("clear index success by subscriber")

			default:
				s.log.Error("unknown subject", "subject", msg.Subject)
			}

		case <-s.stopCh:
			s.log.Info("event subscriber stopped")
			return

		case <-ctx.Done():
			s.log.Info("context cancelled, stopping subscriber", "error", ctx.Err())
			return
		}
	}
}

func (s *Subscriber) Stop() {
	s.log.Info("stopping event subscriber")
	close(s.stopCh)
}
