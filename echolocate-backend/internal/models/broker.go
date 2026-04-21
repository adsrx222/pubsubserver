package models

import (
	"encoding/json"

	"github.com/nats-io/nats.go"
)

type MessageHandler func(msg Message)

type NatsBroker struct {
	Conn *nats.Conn
}

func (b *NatsBroker) Publish(msg Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return b.Conn.Publish(msg.RoomID, data)
}

func (b *NatsBroker) Subscribe(roomID string, handler MessageHandler) (*NatsSubscription, error) {
	sub, err := b.Conn.Subscribe(roomID, func(m *nats.Msg) {
		var jsonMsg Message
		err := json.Unmarshal(m.Data, &jsonMsg); if err != nil {
			return
		}
		handler(jsonMsg)
	})
	if err != nil {
		return nil, err
	}

	return &NatsSubscription{Sub: sub, RoomID: roomID}, nil
}
