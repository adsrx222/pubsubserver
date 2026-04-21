package models

import (
	"github.com/nats-io/nats.go"
)

type NatsSubscription struct {
	Sub    *nats.Subscription
	RoomID string
}

func (s *NatsSubscription) Unsubscribe() error {
	return s.Sub.Unsubscribe()
}
