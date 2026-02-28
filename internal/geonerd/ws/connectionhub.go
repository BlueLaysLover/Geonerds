package ws

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

type ConnectionHub struct {
	Clients    map[string]*models.Client
	Register   chan *models.Client
	Unregister chan *models.Client
}

func NewConnectionHub() *ConnectionHub {
	return &ConnectionHub{
		Clients:    make(map[string]*models.Client),
		Register:   make(chan *models.Client),
		Unregister: make(chan *models.Client),
	}
}

// OnlineUser is the public-facing representation of a connected user.
type OnlineUser struct {
	UID      string `json:"uid"`
	Username string `json:"username"`
}

// broadcastOnlineUsers sends the current online user list to all connected clients.
func (h *ConnectionHub) broadcastOnlineUsers() {
	users := make([]OnlineUser, 0, len(h.Clients))
	for _, c := range h.Clients {
		users = append(users, OnlineUser{UID: c.ID, Username: c.Username})
	}

	resp := models.WSResponse{
		Type: "ONLINE_USERS",
		Payload: map[string]interface{}{
			"users": users,
			"count": len(users),
		},
	}
	jsonData, err := json.Marshal(resp)
	if err != nil {
		return
	}

	for _, c := range h.Clients {
		select {
		case c.Send <- jsonData:
		default:
		}
	}
}

func (h *ConnectionHub) Run() {
	for {
		select {
		case c := <-h.Register:
			h.Clients[c.ID] = c
			log.Printf("[Hub] Client registered: %s (%s)", c.ID, c.Username)
			h.broadcastOnlineUsers()

		case c := <-h.Unregister:
			if _, ok := h.Clients[c.ID]; !ok {
				continue
			}

			// Remove from matchmaking queue
			if c.InQueue != "" {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				_ = GlobalMatchmakerHub.Dequeue(ctx, c.InQueue, c)
				cancel()
			}

			// Remove from room streams (keep Redis state for reconnection)
			if c.RoomCode != "" && GlobalRoomManager != nil {
				GlobalRoomManager.RemoveClientFromRoom(c.RoomCode, c.ID)
				GlobalRoomManager.BroadcastToRoom(c.RoomCode, "PLAYER_DISCONNECTED", map[string]string{
					"uid": c.ID,
				})
			}

			delete(h.Clients, c.ID)
			close(c.Send)
			log.Printf("[Hub] Client unregistered: %s (%s)", c.ID, c.Username)
			h.broadcastOnlineUsers()
		}
	}
}
