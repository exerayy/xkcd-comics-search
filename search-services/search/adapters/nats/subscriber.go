package nats

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/exerayy/xkcd-comics-search/search-services/search/core"
	"github.com/nats-io/nats.go"
)

type Subscriber struct {
	log  *slog.Logger
	conn *nats.Conn
	subs []*nats.Subscription
}

func NewSubscriber(log *slog.Logger, address string) (*Subscriber, error) {
	nc, err := nats.Connect(address)
	if err != nil {
		log.Error("nats connection problem", "address", address, "error", err)
		return nil, err
	}

	slog.Info("connected to broker")

	return &Subscriber{
		log:  log,
		conn: nc,
	}, nil
}

func (s *Subscriber) SubscribeChan(ctx context.Context) (chan *nats.Msg, error) {
	ch := make(chan *nats.Msg, 1)

	err := s.subscribeChan(ctx, core.SubjectUpdated, ch)
	if err != nil {
		return nil, err
	}

	err = s.subscribeChan(ctx, core.SubjectReset, ch)
	if err != nil {
		return nil, err
	}

	s.log.Info("subscribed to events",
		"update_subject", core.SubjectUpdated,
		"reset_subject", core.SubjectReset)

	return ch, nil
}

func (s *Subscriber) subscribeChan(_ context.Context, subject string, ch chan *nats.Msg) error {
	sub, err := s.conn.ChanSubscribe(subject, ch)
	if err != nil {
		s.log.Error("failed to subscribe chan", "subject", subject, "error", err)
		return fmt.Errorf("failed to subscribe chan to %s: %w", subject, err)
	}

	s.subs = append(s.subs, sub)
	return nil
}

func (s *Subscriber) Close() {
	s.log.Info("closing nats subscriber")

	for _, sub := range s.subs {
		if err := sub.Unsubscribe(); err != nil {
			s.log.Error("failed to unsubscribe", "error", err)
		}
	}

	if s.conn != nil && !s.conn.IsClosed() {
		s.conn.Close()
		s.log.Info("nats connection closed")
	}
}
