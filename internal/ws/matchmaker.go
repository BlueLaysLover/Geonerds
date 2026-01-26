package ws

import (
	"log"
	"sync"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

type MatchmakerHub struct {
	Queues      map[string][]*models.Client
	MinPlayers  int
	RoomManager *RoomManager
	mu          sync.Mutex
}

func NewMatchmakerHub(rm *RoomManager) *MatchmakerHub {
	return &MatchmakerHub{
		Queues:      make(map[string][]*models.Client),
		MinPlayers:  3,
		RoomManager: rm,
	}
}

var GlobalMatchmakerHub = NewMatchmakerHub(GlobalRoomManager)

// adds a client in the waiting queue for a particular game and then if
// len(waiting queue for that particular game) > minplayers  , then the
// create room is called

func (m *MatchmakerHub) Enqueue(game string, c *models.Client) *models.Room {
	m.mu.Lock()
	defer m.mu.Unlock()
	log.Println("Enqueuing client for game:", game, "yooyoy", c.ID, c.InQueue, " <-q , room=>", c.InRoom)
	if c.InQueue || c.InRoom {
		log.Println("Client is already in the queue for a game:")
		return nil
	}

	m.Queues[game] = append(m.Queues[game], c)
	c.InQueue = true

	if len(m.Queues[game]) >= m.MinPlayers {
		log.Println("wuhu , enough players to start the game", game)
		room := m.RoomManager.CreateRoom(game)
		for _, player := range m.Queues[game][:m.MinPlayers] {

			room.Clients[player.ID] = player

			player.RoomCode = room.ID
			player.InQueue = false
			player.InRoom = true

		}
		m.Queues[game] = m.Queues[game][m.MinPlayers:]
		return room
	}

	return nil
}

func (m *MatchmakerHub) Remove(c *models.Client) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !c.InQueue {
		log.Println("Client is not in any queue, cannot remove")
		return
	}
	if c.InRoom {
		// client is already in room ,do not remove from queue , but what
		// connection is closed , score update karna padega
		log.Println("Client is already in a room, cannot remove from queue")
		return
	}

	m.Queues[c.RoomCode] = removeClientFromSlice(m.Queues[c.RoomCode], c)
	c.InQueue = false
	c.InRoom = false
	c.RoomCode = ""

}

func (m *MatchmakerHub) ConnectionClose(c *models.Client) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if c.InQueue {
		m.Queues[c.RoomCode] = removeClientFromSlice(m.Queues[c.RoomCode], c)
		c.InQueue = false
		c.RoomCode = ""
	}

	// if not in queue , and in in room
	if c.InRoom {
		// client is already in room ,do not remove from queue , but what
		// connection is closed , score update karna padega
		log.Println("Client is already in a room, will call the update score funjction")
		// call the score logic here before closing
		return
	}

	c.Conn.Close()

}
