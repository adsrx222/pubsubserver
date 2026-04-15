package models

import "time"

type Message struct {
	RoomID   string    `json:"room_id"`
	Username string    `json:"username"`
	Body     string    `json:"body"`
	Time     time.Time `json:"time"`
	Type     string    `json:"type"`
	
}