package ws

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/geonerd"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

type SocketHandler struct {
	// This struct can be used to handle different types of socket events and messages.
	// For example, you can add methods to handle game actions, chat messages, etc.
	GameEngine *geonerd.Engine
}

type MatchmakerHub struct {
	// Queues contls ains waiting list of clients for each game type
	Queues map[string][]*models.Client
	Engine *geonerd.Engine
	mu     sync.Mutex
}

var GlobalMatchmakerHub *MatchmakerHub
var GlobalRoomManager *geonerd.RoomManager

// Create a new MatchmakerHub instance
func NewMatchmakerHub(Engine *geonerd.Engine) *MatchmakerHub {
	return &MatchmakerHub{
		Queues: make(map[string][]*models.Client),
		Engine: Engine,
	}
}

// Enqueue adds a client to the waiting queue for a specific game type
func (m *MatchmakerHub) Enqueue(ctx context.Context, game string, c *models.Client) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	c.InQueue = game

	nowMs := float64(time.Now().UnixMilli())
	key := fmt.Sprintf("queue:%s", game)
	return m.Engine.Rdb.ZAdd(ctx, key, &redis.Z{
		Score:  nowMs,
		Member: c.ID,
	}).Err()
}

// TryMatch checks if there are enough players in the queue to start a game , if yes then it pops the players from the queue and creates a room for them and adds them into the room and return the room state else nil
func (m *MatchmakerHub) TryMatch(ctx context.Context, game string) (*geonerd.RoomState, error) {
	key := fmt.Sprintf("queue:%s", game)

	count, _ := m.Engine.Rdb.ZCard(ctx, key).Result()
	if count < int64(m.Engine.Config.MinPlayers) {
		return nil, nil // Not enough players to start a game
	}

	log.Println("Players in queue for game ", game, count)

	//getting the ids of the players in the queue
	players, err := m.Engine.Rdb.ZPopMin(ctx, key, int64(m.Engine.Config.MinPlayers)).Result()
	if err != nil {
		return nil, err
	}
	log.Println("Players dequeued for game /matchmaking", game, players)
	if len(players) == 0 {
		return nil, nil // No players found in the queue
	}

	hostUID := players[0].Member.(string)

	room, err := m.Engine.CreateRoom(ctx, hostUID, game, m.Engine.Config.MaxPlayers)
	if err != nil {
		return nil, err
	}

	var matchedClients []*models.Client

	for _, player := range players {

		uid := player.Member.(string)

		client, ok := GlobalConnectionHub.Clients[uid]
		if !ok {
			// Client not found in the connection hub, skip this player
			continue
		}

		if _, err := m.Engine.JoinRoom(ctx, room.RoomID, uid); err != nil {
			return nil, err
		}
		// Client joins the room.
		client.InRoom = room.RoomID
		client.InQueue = ""
		matchedClients = append(matchedClients, client)

		//RoomManager

		GlobalRoomManager.AddClientToRoom(room.RoomID, client)

	}

	// A timer for the room , room can also start if all players are ready.
	time.AfterFunc(7*time.Second, func() {

		ctx = context.Background()
		state, err := GlobalRoomManager.GetRoomState(ctx, room.RoomID)

		if err != nil {
			log.Fatal("Failed to retrieve room state :", err)
		}

		if state.Phase == geonerd.RoomPhaseLobby {
			// If the room is still in the lobby phase, we can start the game
			if err := GlobalRoomManager.StartGame(room.RoomID); err != nil {
				log.Fatal("Failed to start game:", err)
			}
		}

	})
	// code coming here , means sucessfully create a room and added some players
	// room in the lobby phase , now we need to send the message to all the clients in the room about the room creation and then they can start the game when they are ready
	log.Println("matchmaking successful, room created with id:", room.RoomID, game)
	// for _, client := range matchedClients {
	// 	//send message regarding the matchmaking
	// }
	GlobalRoomManager.BroadcastToRoom(room.RoomID, "room_created", room)
	return &room, nil
}

func (m *MatchmakerHub) Dequeue(ctx context.Context, game string, c *models.Client) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := fmt.Sprintf("queue:%s", game)
	return m.Engine.Rdb.ZRem(ctx, key, c.ID).Err()
}

func (m *MatchmakerHub) Run() {
	log.Println("MatchmakerHub is running...")
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			supportedGames := []string{"flag", "capital"}
			for _, game := range supportedGames {

				room, err := m.TryMatch(context.Background(), game)
				if err != nil {
					log.Println("Error trying to match players for game", game, ":", err)
					continue
				}
				if room != nil {
					log.Println("Match found for game", game, "Room ID:", room.RoomID)
				}
			}
		}
	}
}
