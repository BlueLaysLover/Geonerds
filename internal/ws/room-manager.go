package ws

import (
	"sync"

	"github.com/google/uuid"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

type RoomManager struct {
	Rooms map[string]*models.Room
	mu    sync.RWMutex
}

func NewRoomManager() *RoomManager {
	return &RoomManager{
		Rooms: make(map[string]*models.Room),
	}
}

var GlobalRoomManager = NewRoomManager()

func (rm *RoomManager) CreateRoom(game string) *models.Room {
	room := &models.Room{
		ID:        uuid.NewString(),
		GameType:  game,
		Clients:   make(map[string]*models.Client),
		Broadcast: make(chan []byte, 256),
	}

	rm.mu.Lock()
	rm.Rooms[room.ID] = room
	rm.mu.Unlock()

	go rm.runRoom(room)
	return room
}

func (rm *RoomManager) runRoom(room *models.Room) {

	for msg := range room.Broadcast {
		for _, c := range room.Clients {
			select {
			case c.Send <- msg:
			default:
			}
		}
	}
}
