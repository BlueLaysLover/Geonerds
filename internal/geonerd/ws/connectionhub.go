package ws

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/geonerd"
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
			// If an old connection for this UID is still in the map, evict it first.
			if old, exists := h.Clients[c.ID]; exists && old != c {
				delete(h.Clients, old.ID)
				func() {
					defer func() { recover() }()
					close(old.Send)
				}()
				log.Printf("[Hub] Evicted stale connection for %s", c.ID)
			}

			h.Clients[c.ID] = c
			log.Printf("[Hub] Client registered: %s (%s)", c.ID, c.Username)
			h.broadcastOnlineUsers()

		case c := <-h.Unregister:
			// Only process if this exact client pointer is still the current one.
			// A newer connection for the same UID may have already replaced it.
			current, ok := h.Clients[c.ID]
			if !ok || current != c {
				// Already evicted or replaced — safely close old Send channel
				func() {
					defer func() { recover() }()
					close(c.Send)
				}()
				continue
			}

			// Remove from matchmaking queue
			if c.InQueue != "" {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				_ = GlobalMatchmakerHub.Dequeue(ctx, c.InQueue, c)
				cancel()
			}

			// Handle room cleanup on disconnect
			if c.RoomCode != "" && GlobalRoomManager != nil {
				roomID := c.RoomCode

				// Check if this is a competitive in-progress game
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				state, err := GlobalRoomManager.GetRoomState(ctx, roomID)
				cancel()

				if err == nil && state.RoomType == geonerd.RoomTypeCompetitive && state.Phase == geonerd.RoomPhaseInRound {
					// Competitive in-progress: instant disconnect penalty.
					// -10 rating for disconnected player, +5 for opponent, game ends immediately.
					GlobalRoomManager.RemoveClientFromRoom(roomID, c.ID)
					disconnectCtx, disconnectCancel := context.WithTimeout(context.Background(), 10*time.Second)
					GlobalRoomManager.HandleCompetitiveDisconnect(disconnectCtx, roomID, c.ID)
					disconnectCancel()
					log.Printf("[Hub] Competitive player %s disconnected from room %s (instant penalty)", c.ID, roomID)
				} else {
					// Non-competitive or lobby: full removal
					GlobalRoomManager.HandlePlayerDisconnect(roomID, c.ID)
					GlobalRoomManager.RemoveClientFromRoom(roomID, c.ID)
					GlobalRoomManager.BroadcastToRoom(roomID, "PLAYER_DISCONNECTED", map[string]interface{}{
						"uid":           c.ID,
						"reconnectable": false,
					})
				}
			}

			delete(h.Clients, c.ID)
			close(c.Send)
			log.Printf("[Hub] Client unregistered: %s (%s)", c.ID, c.Username)
			h.broadcastOnlineUsers()
		}
	}
}
