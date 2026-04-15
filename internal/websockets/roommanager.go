package websockets

import (
	"echolocate-backend/internal/models"
	"errors"
	"sync"
)

type RoomData struct {
	capacity int
	members  map[*Client]bool
}

type RoomManager struct {
	rooms map[string]*RoomData
	mu    sync.RWMutex
}

func (r *RoomManager) JoinRoom(client *Client, roomID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, ok := r.rooms[roomID]
	if !ok {
		return errors.New("Room Does Not Exist!")
	}

	// add client to RoomManager
	r.rooms[roomID].members[client] = true

	//increment room count
	r.rooms[roomID].capacity += 1

	// track room on Client Struct
	client.Rooms[roomID] = true

	return nil
}

func (r *RoomManager) LeaveRoom(client *Client, roomID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, ok := r.rooms[roomID]
	if ok {
		// remove client from RoomManager
		r.rooms[roomID].members[client] = false

		//decrement room count
		r.rooms[roomID].capacity -= 1

		// remove room on Client Struct
		client.Rooms[roomID] = false
	}
}

func (r *RoomManager) BroadcastLocal(client *Client, roomID string, msg *models.Message) {
	// could add logic here:
	// - check room exists
	// - filter users
	// - metrics/logging

	_, ok := r.rooms[roomID]
	if ok {
		client.Hub.Broadcast(roomID, msg)
	}
}
