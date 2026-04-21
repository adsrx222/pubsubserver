package models

import (
	"time"
)

type Message struct {
	RoomID   string    `json:"room_id"`
	UID      string    `json:"uid"`
	Username string    `json:"username"`
	Body     string    `json:"body"`
	Time     time.Time `json:"time"`
	Type     int       `json:"type"`
}
