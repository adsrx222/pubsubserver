package models

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"time"
)

type RoomMetaData struct {
	UIDs     []string
	Capacity int
}

type Hub struct {
	rClients  map[string]map[*Client]bool
	rCapacity map[string]*RoomMetaData
	rHistory  map[string]*MessageQueue
	mu        sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		rClients:  make(map[string]map[*Client]bool),
		rCapacity: make(map[string]*RoomMetaData),
		rHistory:  make(map[string]*MessageQueue),
	}
}

func (h *Hub) Register(roomID string, client *Client, server *Server) error {
	sub, err := server.Broker.Subscribe(roomID, func(msg Message) {
		fmt.Printf("[NATS callback] firing for client=%s msgUID=%s", client.UID, msg.UID)

		// do not echo messages to those who sent it
		if msg.UID == client.UID || msg.UID == "" {
			return
		}

		// remove msg uid to prevent uids from being publically exposed
		msg.UID = ""

		marshal_json, err := json.Marshal(msg)
		if err != nil {
			return
		}

		client.writeMu.Lock()
		defer client.writeMu.Unlock()

		if err := client.Conn.WriteMessage(1, marshal_json); err != nil {
			fmt.Printf("[NATS callback] WriteMessage error: %v\n", err)
		}
	})
	if err != nil {
		return err
	}

	client.Sub = sub

	h.mu.Lock()

	if _, ok := h.rClients[roomID]; !ok {
		h.createRoomLocked(roomID)
	}

	h.rClients[roomID][client] = true
	rm := h.rCapacity[roomID]
	rm.Capacity += 1
	rm.UIDs = append(rm.UIDs, client.UID)

	h.mu.Unlock()

	// start async reading ws messages
	go h.ReadMessages(client, server)

	return nil
}

func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	roomID := client.Sub.RoomID

	delete(h.rClients[roomID], client)

	rm := h.rCapacity[roomID]
	rm.Capacity -= 1
	rm.UIDs = slices.DeleteFunc(rm.UIDs, func(e string) bool {
		return e == client.UID
	})

	client.Sub.Unsubscribe()
}

func (h *Hub) Broadcast(msg Message, client *Client, server *Server) {
	h.mu.RLock()
	isInRoom := h.rClients[msg.RoomID][client]
	h.mu.RUnlock()

	if !isInRoom {
		fmt.Println("[Broadcast] DROPPING message")
		return
	}

	if err := server.Broker.Publish(msg); err != nil {
		fmt.Printf("[Broadcast] Publish error: %v\n", err)
		return
	}
}

func (h *Hub) GetClients(client *Client) []string {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return h.rCapacity[client.Sub.RoomID].UIDs
}

func (h *Hub) GetMessageHistory(client *Client) []byte {
	h.mu.RLock()
	defer h.mu.RUnlock()

	mq, ok := h.rHistory[client.Sub.RoomID]
	if !ok {
		return nil
	}

	data, err := json.Marshal(mq.Items())
	if err != nil {
		return nil
	}

	return data
}

func (h *Hub) GetCapacity(roomID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	cm, ok := h.rCapacity[roomID]
	if !ok {
		return -99999
	}

	return cm.Capacity
}

// CreateRoom is the public API — acquires the lock itself.
func (h *Hub) CreateRoom(roomID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.createRoomLocked(roomID)
}

// createRoomLocked is the internal helper — caller must already hold h.mu.Lock().
func (h *Hub) createRoomLocked(roomID string) {
	h.rClients[roomID] = map[*Client]bool{}
	h.rCapacity[roomID] = &RoomMetaData{}
	h.rHistory[roomID] = &MessageQueue{}
}

func (h *Hub) DeleteRoom(roomID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.rClients, roomID)
	delete(h.rCapacity, roomID)
	delete(h.rHistory, roomID)
}

func (h *Hub) ReadMessages(client *Client, server *Server) {
	defer h.Unregister(client)

	for {
		_, raw, err := client.Conn.ReadMessage()
		if err != nil {
			return
		}

		var jsonMsg Message
		if err := json.Unmarshal(raw, &jsonMsg); err != nil {
			continue
		}

		jsonMsg.RoomID = client.Sub.RoomID
		jsonMsg.UID = client.UID

		h.Broadcast(jsonMsg, client, server)
	}
}

func (h *Hub) CleanRoom(ctx context.Context) {
	fmt.Println("CleanRoom goroutine started!")

	for {
		select {
		case <-time.After(5 * time.Minute):
		case <-ctx.Done():
			fmt.Println("CleanRoom monitor stopping...")
			return
		}

		var roomsToDelete []string

		h.mu.RLock()
		for roomID, metadata := range h.rCapacity {
			if metadata.Capacity == 0 {
				roomsToDelete = append(roomsToDelete, roomID)
			}
		}
		h.mu.RUnlock()

		h.mu.Lock()
		roomsToDelete = slices.DeleteFunc(roomsToDelete, func(n string) bool {
			meta, exists := h.rCapacity[n]
			return !exists || meta.Capacity != 0
		})
		h.mu.Unlock()

		for _, roomID := range roomsToDelete {
			h.DeleteRoom(roomID)
		}
	}
}
