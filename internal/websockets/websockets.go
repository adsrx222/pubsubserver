package websockets

import (
	"echolocate-backend/internal/models"
)

type Client struct {
	Conn     Conn
	Send     chan *models.Message
	UserID   string
	Username string
	Rooms    map[string]bool
	Hub      Hub
}

// Hub Manages Connections Between Rooms and Clients
type Hub interface {
	Register(client *Client)
	Unregister(client *Client)
	Broadcast(roomID string, msg *models.Message)
}

type Conn interface {
	ReadMessage() (*models.Message, error)
	WriteMessage(msg *models.Message) error
	Close() error
}

type roomManager interface {
	JoinRoom(client *Client, roomID string) error
	LeaveRoom(client *Client, roomID string)
	BroadcastLocal(client *Client, roomID string, msg *models.Message)
}