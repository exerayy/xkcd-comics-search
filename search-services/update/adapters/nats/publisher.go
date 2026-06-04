package nats

import (
	"log/slog"

	"github.com/exerayy/xkcd-comics-search/search-services/update/core"
	"github.com/nats-io/nats.go"
)

type Publisher struct {
	log  *slog.Logger
	conn *nats.Conn
}

func NewPublisher(log *slog.Logger, address string) (*Publisher, error) {
	nc, err := nats.Connect(address)
	if err != nil {
		log.Error("nats connection problem", "address", address, "error", err)
		return nil, err
	}

	slog.Info("connected to broker")

	return &Publisher{
		log:  log,
		conn: nc,
	}, nil
}

func (p *Publisher) PublishUpdatedEvent() error {
	return p.publish(core.SubjectUpdated, []byte("XKCD DB has been updated"))
}

func (p *Publisher) PublishResetEvent() error {
	return p.publish(core.SubjectReset, []byte("XKCD DB has been reset"))
}

func (p *Publisher) publish(subject string, data []byte) error {
	err := p.conn.Publish(subject, data)
	if err != nil {
		p.log.Error("could not publish message", "subject", subject, "error", err)
		return err
	}

	p.log.Info("published message", "subject", subject)
	return nil
}

func (p *Publisher) Flush() error {
	err := p.conn.Flush()
	if err != nil {
		p.log.Error("could not flush", "error", err)
		return err
	}
	return nil
}

func (p *Publisher) Close() {
	p.conn.Close()
}
