package ws

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/sharmaurvik/Flags-Guesser.git/data"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/geonerd"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

type MatchmakerHub struct {
	Engine *geonerd.Engine
	mu     sync.Mutex
}

var GlobalMatchmakerHub *MatchmakerHub
var GlobalRoomManager *geonerd.RoomManager

func NewMatchmakerHub(engine *geonerd.Engine) *MatchmakerHub {
	return &MatchmakerHub{
		Engine: engine,
	}
}

// Enqueue adds a client to the Redis sorted set queue for a game mode.
func (m *MatchmakerHub) Enqueue(ctx context.Context, game string, c *models.Client) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	c.InQueue = game
	nowMs := float64(time.Now().UnixMilli())
	key := queueKey(game)
	return m.Engine.Rdb.ZAdd(ctx, key, &redis.Z{
		Score:  nowMs,
		Member: c.ID,
	}).Err()
}

// Dequeue removes a client from the queue.
func (m *MatchmakerHub) Dequeue(ctx context.Context, game string, c *models.Client) error {
	if game == "" {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	key := queueKey(game)
	c.InQueue = ""
	return m.Engine.Rdb.ZRem(ctx, key, c.ID).Err()
}

// TryMatchPractice checks the practice queue for a mode and creates a room.
func (m *MatchmakerHub) TryMatchPractice(ctx context.Context, game string) (*geonerd.RoomState, error) {
	key := queueKey(game)

	count, _ := m.Engine.Rdb.ZCard(ctx, key).Result()
	if count < int64(m.Engine.Config.MinPlayers) {
		return nil, nil
	}

	players, err := m.Engine.Rdb.ZPopMin(ctx, key, int64(m.Engine.Config.MinPlayers)).Result()
	if err != nil || len(players) == 0 {
		return nil, err
	}

	hostUID := players[0].Member.(string)
	room, err := m.Engine.CreatePracticeRoom(ctx, hostUID, game, m.Engine.Config.MaxPlayers)
	if err != nil {
		return nil, err
	}

	for _, player := range players {
		uid := player.Member.(string)
		client, ok := GlobalConnectionHub.Clients[uid]
		if !ok {
			continue
		}

		if uid != hostUID {
			if _, err := m.Engine.JoinRoom(ctx, room.RoomID, uid); err != nil {
				continue
			}
		}

		// Ensure user exists in MongoDB
		_, _ = data.FindOrCreateUser(ctx, uid, "", "")

		client.InQueue = ""
		GlobalRoomManager.AddClientToRoom(room.RoomID, client)
	}

	GlobalRoomManager.BroadcastToRoom(room.RoomID, "ROOM_CREATED", room)

	// Auto-start after countdown
	go func() {
		time.Sleep(time.Duration(m.Engine.Config.CountdownSeconds) * time.Second)
		ctx := context.Background()
		state, err := GlobalRoomManager.GetRoomState(ctx, room.RoomID)
		if err != nil {
			return
		}
		if state.Phase == geonerd.RoomPhaseLobby {
			if err := GlobalRoomManager.StartGame(room.RoomID); err != nil {
				log.Printf("[Matchmaker] Failed to start practice game %s: %v", room.RoomID, err)
			}
		}
	}()

	log.Printf("[Matchmaker] Practice match created: room=%s mode=%s players=%d", room.RoomID, game, len(players))
	return &room, nil
}

// TryMatchCompetitive checks the competitive queue and creates 1v1 rooms.
func (m *MatchmakerHub) TryMatchCompetitive(ctx context.Context) (*geonerd.RoomState, error) {
	key := queueKey("competitive")

	count, _ := m.Engine.Rdb.ZCard(ctx, key).Result()
	if count < 2 {
		return nil, nil
	}

	players, err := m.Engine.Rdb.ZPopMin(ctx, key, 2).Result()
	if err != nil || len(players) < 2 {
		return nil, err
	}

	p1UID := players[0].Member.(string)
	p2UID := players[1].Member.(string)

	// Ensure both users exist in MongoDB
	_, _ = data.FindOrCreateUser(ctx, p1UID, "", "")
	_, _ = data.FindOrCreateUser(ctx, p2UID, "", "")

	room, err := m.Engine.CreateCompetitiveRoom(ctx, p1UID, p2UID)
	if err != nil {
		return nil, err
	}

	for _, uid := range []string{p1UID, p2UID} {
		client, ok := GlobalConnectionHub.Clients[uid]
		if !ok {
			continue
		}
		client.InQueue = ""
		GlobalRoomManager.AddClientToRoom(room.RoomID, client)
	}

	GlobalRoomManager.BroadcastToRoom(room.RoomID, "ROOM_CREATED", room)

	// Auto-start competitive after shorter countdown
	go func() {
		time.Sleep(3 * time.Second)
		ctx := context.Background()
		state, err := GlobalRoomManager.GetRoomState(ctx, room.RoomID)
		if err != nil {
			return
		}
		if state.Phase == geonerd.RoomPhaseLobby {
			if err := GlobalRoomManager.StartGame(room.RoomID); err != nil {
				log.Printf("[Matchmaker] Failed to start competitive game %s: %v", room.RoomID, err)
			}
		}
	}()

	log.Printf("[Matchmaker] Competitive match created: room=%s %s vs %s", room.RoomID, p1UID, p2UID)
	return &room, nil
}

// Run polls queues periodically for matchmaking.
func (m *MatchmakerHub) Run() {
	log.Println("[Matchmaker] Running...")
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		ctx := context.Background()

		// Practice modes
		for _, modeID := range m.Engine.Modes.AllIDs() {
			if _, err := m.TryMatchPractice(ctx, modeID); err != nil {
				log.Printf("[Matchmaker] practice match error for %s: %v", modeID, err)
			}
		}

		// Competitive 1v1
		if _, err := m.TryMatchCompetitive(ctx); err != nil {
			log.Printf("[Matchmaker] competitive match error: %v", err)
		}
	}
}

func queueKey(game string) string {
	return fmt.Sprintf("geonerd:queue:%s", game)
}
