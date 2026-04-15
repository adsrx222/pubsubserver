package broker

import (
	"context"
	"echolocate-backend/internal/models"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"
)

// Using Connection URL, Create NATS Message Broker Service
func NewNatsBroker(url string) (*NatsBroker, error) {
	conn, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}

	return &NatsBroker{
		conn: conn,
	}, nil
}

// Publish Message Stuct By RoomID
func (b *NatsBroker) Publish(ctx context.Context, roomID string, msg *models.Message) error {
	subject := b.subject(roomID)

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return b.conn.Publish(subject, data)
}

// Subscribe by roomID, using message handler function. Message Handler must unmarshall message.
func (b *NatsBroker) Subscribe(ctx context.Context, roomID string, handler MessageHandler) (Subscription, error) {
	subject := b.subject(roomID)

	sub, err := b.conn.Subscribe(subject, func(m *nats.Msg) {
		handler(m.Data)
	})
	if err != nil {
		return nil, err
	}

	return &NatsSubscription{sub: sub}, nil
}

//returns room.(subject) to divide rooms by roomID
func (b *NatsBroker) subject(roomID string) string {
	return fmt.Sprintf("room.%s", roomID)
}

// Unsubscribe NATS Client
func (s *NatsSubscription) Unsubscribe() error {
	return s.sub.Unsubscribe()
}