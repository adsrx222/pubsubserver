package models

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Client struct {
	UID     string
	Conn    *websocket.Conn
	Sub     *NatsSubscription
	mu      *sync.RWMutex
	writeMu sync.Mutex
}
