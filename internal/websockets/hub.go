package websockets

import (
	"echolocate-backend/internal/models"
	"sync"
)

type HubImpl struct {
	rooms map[string]map[*Client]bool
	mu sync.RWMutex
}

func NewHub() *HubImpl {
	return &HubImpl{
		rooms: make(map[string]map[*Client]bool),
	}
}

func (h *HubImpl) Register(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if client.Rooms == nil {
		client.Rooms = make(map[string]bool)
	}
}

func (h *HubImpl) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for roomID := range client.Rooms {
		if clients, ok := h.rooms[roomID]; ok {
			delete(clients, client)
		}
	}

	close(client.Send)
}

func (h *HubImpl) Broadcast(roomID string, msg *models.Message) {
	h.mu.RLock()
	clients, ok := h.rooms[roomID]
	h.mu.RUnlock()

	if !ok {
		return
	}

	for client := range clients {
		select {
		case client.Send <- msg:
		default:
			//nonblocking
		}
	}
}
