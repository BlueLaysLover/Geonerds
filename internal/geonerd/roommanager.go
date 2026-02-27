package geonerd

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"sync"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

type RoomManager struct {
	Engine *Engine
	// Active connections mapped by RoomID
	// Used to broadcast messages to players in a specific room
	Mu      sync.RWMutex
	Streams map[string]map[string]*models.Client // RoomID -> UserID -> Client
}

func NewRoomManager(engine *Engine) *RoomManager {
	return &RoomManager{
		Engine:  engine,
		Streams: make(map[string]map[string]*models.Client),
	}
}

// AddClientToRoom registers a websocket connection to a room for broadcasting
func (rm *RoomManager) AddClientToRoom(roomID string, client *models.Client) {
	rm.Mu.Lock()
	defer rm.Mu.Unlock()
	if _, ok := rm.Streams[roomID]; !ok {
		rm.Streams[roomID] = make(map[string]*models.Client)
	}
	rm.Streams[roomID][client.ID] = client

	log.Println("Client added to room:", roomID, "Client ID:", client.ID)
}

// BroadcastToRoom sends a message to everyone in the room
func (rm *RoomManager) BroadcastToRoom(roomID string, msgType string, payload interface{}) {
	rm.Mu.RLock()
	clients, ok := rm.Streams[roomID]
	rm.Mu.RUnlock()

	if !ok {
		return
	}

	data, _ := json.Marshal(map[string]interface{}{
		"type":    msgType,
		"payload": payload,
	})

	for _, client := range clients {
		client.Send <- data
	}
}

// HandleJoin manages a client's request to join a room
func (rm *RoomManager) HandleJoin(ctx context.Context, roomID, uid string, client *models.Client) {
	// Use Engine to update Redis state
	state, err := rm.Engine.JoinRoom(ctx, roomID, uid)
	if err != nil {
		client.Send <- []byte(`{"error": "` + err.Error() + `"}`)
		return
	}

	// 2. Track this client in our Manager
	rm.AddClientToRoom(roomID, client)

	// 3. Notify everyone in the room
	rm.BroadcastToRoom(roomID, "PLAYER_JOINED", state)
}

// func (rm *RoomManager) HandleReady(ctx context.Context, roomID, uid string) {
// 	// 1. Update state in Redis
// 	started, err := rm.Engine.SetReady(ctx, roomID, uid)
// 	if err != nil {
// 		return
// 	}

// 	// 2. If the engine says "Game Started", push the first question
// 	if started {
// 		// We fetch the round the engine just created
// 		round, _ := rm.Engine.Repo.GetRound(ctx, roomID)
// 		rm.BroadcastToRoom(roomID, "GAME_STARTING", round)
// 	}
// }

func (rm *RoomManager) GetRoomState(ctx context.Context, roomID string) (RoomState, error) {
	state, err := rm.Engine.Repo.GetRoomState(ctx, roomID)
	if err != nil {
		return RoomState{}, err
	}
	return state, nil
}

// StartGame starts the game in the specified room and changes RoomPhaseLobby to PhaseInRound
func (rm *RoomManager) StartGame(roomID string) error {
	log.Println("GAME STARTINGGGG")
	ctx := context.Background()
	state, err := rm.GetRoomState(ctx, roomID)
	if err != nil {
		return err
	}

	if state.Phase != RoomPhaseLobby {
		return errors.New("room not in lobby state")
	}

	state.Phase = RoomPhaseInRound

	if err := rm.Engine.Repo.UpdateRoomState(ctx, state, rm.Engine.Config.RoomTTLSeconds); err != nil {
		return err
	}

	nowMs, err := rm.Engine.Repo.NowMs(ctx)
	if err != nil {
		log.Println("Error getting redis time")
		return err
	}

	questionsJSON, err := rm.Engine.QuestionJSON(ctx, roomID)
	if err != nil {
		return err
	}
	// questions are stored in the redis now
	err = rm.Engine.Repo.StoreRoomQuestions(ctx, roomID, questionsJSON, int(rm.Engine.Config.RoomTTLSeconds))
	if err != nil {
		log.Println("Questions succesfully stored in redis")
	}

	// Now with the game flow ? loading the question[0] for everyone and
	// broadcasting it to all clients

	// When a player progresses , notify others maybe ??
	// rm.BroadcastToRoom(roomID, "QUESTION_ARRIVED", questionsJSON[0])

	rm.Mu.RLock()
	clients, ok := rm.Streams[roomID]
	rm.Mu.RUnlock()

	if !ok || len(clients) == 0 {
		return errors.New("no clients connected")
	}

	for _, client := range clients {

		rm.Engine.Repo.InitPlayerState(ctx, client.RoomCode, client.ID, nowMs, DefaultEngineConfig().RoomTTLSeconds)

		err := rm.SendQuestionToPlayer(ctx, roomID, 0, client)
		if err != nil {
			log.Println("Error sending question to player:", err, client.ID)
		}
	}

	return nil
}

func (rm *RoomManager) SendQuestionToPlayer(ctx context.Context, roomID string, index int, client *models.Client) error {
	question, err := rm.Engine.Repo.GetQuestionAtIndex(ctx, roomID, index)
	if err != nil {
		return err
	}

	client.Send <- []byte(`{"type": "QUESTION_ARRIVED", "payload": ` + string(question) + `}`)
	return nil
}
