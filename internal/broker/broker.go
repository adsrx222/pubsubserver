package broker

import (
	"context"
	"echolocate-backend/internal/models"

	nats "github.com/nats-io/nats.go"
)

type Subscription interface {
	Unsubscribe() error
}

type Broker interface {
	Publish(ctx context.Context, roomID string, msg *models.Message) error
	Subscribe(ctx context.Context, roomID string, handler MessageHandler) (Subscription, error)
}

type MessageHandler func(msg []byte)

type NatsBroker struct {
	conn *nats.Conn
}

type NatsSubscription struct {
	sub *nats.Subscription
}
