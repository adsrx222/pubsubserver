package websockets

import (
	"echolocate-backend/internal/models"
	"encoding/json"
	"fmt"

	"github.com/gorilla/websocket"
)

type WSConn struct {
    conn *websocket.Conn
}

func (c *WSConn) ReadMessage() (*models.Message, error) {
    _, payload, err := c.conn.ReadMessage()
    if err != nil {
        return nil, err
    }

    if len(payload) > 8*1024 {
        return nil, fmt.Errorf("message too large")
    }

    var msg models.Message
    if err := json.Unmarshal(payload, &msg); err != nil {
        return nil, err
    }

    return &msg, nil
}

func (c *WSConn) WriteMessage(msg *models.Message) error {
    data, err := json.Marshal(msg)
    if err != nil {
        return err
    }

    return c.conn.WriteMessage(1, data)
}

func (c *WSConn) Close() error {
	return c.Close()
}
