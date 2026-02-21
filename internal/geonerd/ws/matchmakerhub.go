package ws

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/sharmaurvik/Flags-Guesser.git/data"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/geonerd"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

type SocketHandler struct {
	// This struct can be used to handle different types of socket events and messages.
	// For example, you can add methods to handle game actions, chat messages, etc.
	GameEngine *geonerd.Engine
}

type MatchmakerHub struct {
	// Queues contains waiting list of clients for each game type
	Queues map[string][]*models.Client
	Engine *geonerd.Engine
	mu     sync.Mutex
}

// Create a new MatchmakerHub instance
func NewMatchmakerHub(Engine *geonerd.Engine) *MatchmakerHub {
	return &MatchmakerHub{
		Queues: make(map[string][]*models.Client),
		Engine: Engine,
	}
}

var engineConfig = geonerd.DefaultEngineConfig()
var gameEngine = geonerd.NewEngine(data.Rdb, engineConfig)

var GlobalMatchmakerHub = NewMatchmakerHub(gameEngine)

// Enqueue adds a client to the waiting queue for a specific game type.
func (m *MatchmakerHub) Enqueue(ctx context.Context, game string, c *models.Client) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	nowMs := float64(time.Now().UnixMilli())
	key := fmt.Sprintf("queue:%s", game)
	return m.Engine.Rdb.ZAdd(ctx, key, &redis.Z{
		Score:  nowMs,
		Member: c.ID,
	}).Err()
}

func (m *MatchmakerHub) TryMatch(ctx context.Context, game string) (*geonerd.RoomState, error) {
	key := fmt.Sprintf("queue:%s", game)

	count, _ := m.Engine.Rdb.ZCard(ctx, key).Result()
	if count < int64(m.Engine.Config.MinPlayers) {
		return nil, nil // Not enough players to start a game
	}

	//getting the ids of the players in the queue
	players, err := m.Engine.Rdb.ZPopMin(ctx, key, int64(m.Engine.Config.MinPlayers)).Result()
	if err != nil {
		return nil, err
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

		matchedClients = append(matchedClients, client)
	}

	// code coming here , means sucessfully create a room and added some players
	// room in the lobby phase , now we need to send the message to all the clients in the room about the room creation and then they can start the game when they are ready

	for _, client := range matchedClients {
		//send message regarding the matchmaking
	}

	return &room, nil
}
