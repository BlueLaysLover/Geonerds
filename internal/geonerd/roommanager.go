package geonerd

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

// RoomManager manages active WebSocket connections per room and orchestrates
// the game lifecycle (lobby → countdown → in_round → completed).
type RoomManager struct {
	Engine  *Engine
	Mu      sync.RWMutex
	Streams map[string]map[string]*models.Client // RoomID -> UID -> Client
}

func NewRoomManager(engine *Engine) *RoomManager {
	return &RoomManager{
		Engine:  engine,
		Streams: make(map[string]map[string]*models.Client),
	}
}

// AddClientToRoom registers a websocket connection for broadcasting.
func (rm *RoomManager) AddClientToRoom(roomID string, client *models.Client) {
	rm.Mu.Lock()
	defer rm.Mu.Unlock()
	if _, ok := rm.Streams[roomID]; !ok {
		rm.Streams[roomID] = make(map[string]*models.Client)
	}
	rm.Streams[roomID][client.ID] = client
	client.RoomCode = roomID
	log.Printf("[RoomManager] Client %s added to room %s", client.ID, roomID)
}

// RemoveClientFromRoom removes a client from the in-memory room map.
func (rm *RoomManager) RemoveClientFromRoom(roomID string, uid string) {
	rm.Mu.Lock()
	defer rm.Mu.Unlock()
	if clients, ok := rm.Streams[roomID]; ok {
		delete(clients, uid)
		if len(clients) == 0 {
			delete(rm.Streams, roomID)
		}
	}
}

// BroadcastToRoom sends a JSON message to all connected clients in the room.
func (rm *RoomManager) BroadcastToRoom(roomID string, msgType string, payload interface{}) {
	rm.Mu.RLock()
	clients, ok := rm.Streams[roomID]
	rm.Mu.RUnlock()

	if !ok {
		return
	}

	resp := models.WSResponse{Type: msgType, Payload: payload}
	jsonData, err := json.Marshal(resp)
	if err != nil {
		log.Printf("[RoomManager] broadcast marshal error: %v", err)
		return
	}

	for _, client := range clients {
		select {
		case client.Send <- jsonData:
		default:
			log.Printf("[RoomManager] client %s send channel full, dropping message", client.ID)
		}
	}
}

// SendToClient sends a JSON message to a specific client.
func (rm *RoomManager) SendToClient(client *models.Client, msgType string, payload interface{}) {
	resp := models.WSResponse{Type: msgType, Payload: payload}
	jsonData, err := json.Marshal(resp)
	if err != nil {
		return
	}
	select {
	case client.Send <- jsonData:
	default:
	}
}

// SendError sends an error message to a specific client.
func (rm *RoomManager) SendError(client *models.Client, errMsg string) {
	resp := models.WSResponse{Type: "error", Error: errMsg}
	jsonData, _ := json.Marshal(resp)
	select {
	case client.Send <- jsonData:
	default:
	}
}

// ---------------------------------------------------------------------------
// Game lifecycle
// ---------------------------------------------------------------------------

// GetRoomState fetches the current room state from Redis.
func (rm *RoomManager) GetRoomState(ctx context.Context, roomID string) (RoomState, error) {
	return rm.Engine.Repo.GetRoomState(ctx, roomID)
}

// StartGame transitions a room from lobby → in_round.
// Generates questions, initializes all player states, and sends the first question.
func (rm *RoomManager) StartGame(roomID string) error {
	ctx := context.Background()

	state, err := rm.GetRoomState(ctx, roomID)
	if err != nil {
		return err
	}
	if state.Phase != RoomPhaseLobby {
		return errors.New("room not in lobby state")
	}

	// Generate and store all questions
	if err := rm.Engine.GenerateAndStoreQuestions(ctx, roomID); err != nil {
		log.Printf("[RoomManager] Failed to generate questions for room %s: %v", roomID, err)
		return err
	}

	// Transition to in_round
	nowMs, _ := rm.Engine.Repo.NowMs(ctx)
	state.Phase = RoomPhaseInRound
	state.LastActivityMs = nowMs
	if err := rm.Engine.Repo.UpdateRoomState(ctx, state, rm.Engine.Config.RoomTTLSeconds); err != nil {
		return err
	}

	// Set a room-level deadline (e.g. 10 min max game duration)
	deadline := nowMs + int64(state.QuestionsPerGame)*15000 + 60000
	_ = rm.Engine.Repo.SetRoomDeadline(ctx, roomID, deadline)

	// Initialize player states and send first question
	rm.Mu.RLock()
	clients := rm.Streams[roomID]
	rm.Mu.RUnlock()

	if len(clients) == 0 {
		return errors.New("no clients connected")
	}

	// Notify everyone that the game is starting
	rm.BroadcastToRoom(roomID, "GAME_STARTING", map[string]interface{}{
		"room_id":            roomID,
		"room_type":          string(state.RoomType),
		"mode_id":            state.ModeID,
		"questions_per_game": state.QuestionsPerGame,
	})

	for _, client := range clients {
		if err := rm.Engine.Repo.InitPlayerState(ctx, roomID, client.ID, nowMs, rm.Engine.Config.RoomTTLSeconds); err != nil {
			log.Printf("[RoomManager] Failed to init player state for %s: %v", client.ID, err)
			continue
		}

		if err := rm.SendQuestionToPlayer(ctx, roomID, 0, client); err != nil {
			log.Printf("[RoomManager] Failed to send first question to %s: %v", client.ID, err)
		}
	}

	log.Printf("[RoomManager] Game started in room %s (%s mode, %d questions)",
		roomID, state.ModeID, state.QuestionsPerGame)
	return nil
}

// SendQuestionToPlayer sends a sanitized question (no answer key) to a specific player.
func (rm *RoomManager) SendQuestionToPlayer(ctx context.Context, roomID string, index int, client *models.Client) error {
	cq, err := rm.Engine.GetClientQuestion(ctx, roomID, index)
	if err != nil {
		return err
	}

	rm.SendToClient(client, "QUESTION", cq)
	return nil
}

// HandleAnswer processes a player's answer, advances them, and checks completion.
func (rm *RoomManager) HandleAnswer(ctx context.Context, sub AnswerSubmission, client *models.Client) {
	result, err := rm.Engine.SubmitAnswer(ctx, sub)
	if err != nil {
		rm.SendError(client, err.Error())
		return
	}

	// Send result to the answering player
	rm.SendToClient(client, "ANSWER_RESULT", result)

	// Resolve username for progress broadcast
	progressName := result.UID
	if names, err := data.GetUsernamesByUIDs(ctx, []string{result.UID}); err == nil {
		if n, ok := names[result.UID]; ok {
			progressName = n
		}
	}

	// Notify other players about progress
	rm.BroadcastToRoom(sub.RoomID, "PLAYER_PROGRESS", map[string]interface{}{
		"uid":            result.UID,
		"username":       progressName,
		"question_index": result.QuestionIndex + 1,
		"score":          result.NewScore,
		"streak":         result.NewStreak,
		"finished":       result.Finished,
	})

	if result.Finished {
		// Check if the whole room is done
		completed, err := rm.Engine.CheckRoomCompletion(ctx, sub.RoomID)
		if err != nil {
			log.Printf("[RoomManager] completion check error: %v", err)
			return
		}

		if completed {
			rm.HandleGameOver(ctx, sub.RoomID)
		}
	} else {
		// For infinite practice: generate more questions if player is approaching the end
		state, _ := rm.Engine.Repo.GetRoomState(ctx, sub.RoomID)
		if state.QuestionsPerGame == 0 {
			qCount, _ := rm.Engine.Repo.GetQuestionCount(ctx, sub.RoomID)
			nextIdx := int64(result.QuestionIndex + 1)
			if nextIdx >= qCount-3 {
				// Append 10 more questions
				if err := rm.Engine.AppendQuestions(ctx, sub.RoomID, 10); err != nil {
					log.Printf("[RoomManager] Failed to append questions for infinite practice: %v", err)
				}
			}
		}

		// Send next question to this player
		if err := rm.SendQuestionToPlayer(ctx, sub.RoomID, result.QuestionIndex+1, client); err != nil {
			log.Printf("[RoomManager] Failed to send next question to %s: %v", client.ID, err)
		}
	}
}

// HandleGameOver processes end-of-game: broadcasts scores, handles ELO for competitive.
func (rm *RoomManager) HandleGameOver(ctx context.Context, roomID string) {
	state, err := rm.Engine.Repo.GetRoomState(ctx, roomID)
	if err != nil {
		return
	}

	scores, err := rm.Engine.GetRoomScores(ctx, roomID)
	if err != nil {
		return
	}

	// Build scoreboard
	type ScoreEntry struct {
		UID      string `json:"uid"`
		Username string `json:"username"`
		Score    int64  `json:"score"`
	}

	// Resolve usernames for all players
	allUIDs := make([]string, 0, len(scores))
	for uid := range scores {
		allUIDs = append(allUIDs, uid)
	}
	names, _ := data.GetUsernamesByUIDs(ctx, allUIDs)

	var scoreboard []ScoreEntry
	for uid, score := range scores {
		scoreboard = append(scoreboard, ScoreEntry{UID: uid, Username: names[uid], Score: score})
	}

	gameOverPayload := map[string]interface{}{
		"room_id":    roomID,
		"room_type":  string(state.RoomType),
		"scoreboard": scoreboard,
		"names":      names,
	}

	// For competitive 1v1, compute ELO changes
	if state.RoomType == RoomTypeCompetitive {
		rm.handleCompetitiveResult(ctx, roomID, scores, gameOverPayload)
	}

	rm.BroadcastToRoom(roomID, "GAME_OVER", gameOverPayload)

	// Schedule cleanup after 30 seconds
	go func() {
		time.Sleep(30 * time.Second)
		_ = rm.Engine.CleanupRoom(context.Background(), roomID)
		rm.Mu.Lock()
		delete(rm.Streams, roomID)
		rm.Mu.Unlock()
	}()

	log.Printf("[RoomManager] Game over in room %s", roomID)
}

// handleCompetitiveResult computes ELO rating changes for a 1v1 match.
func (rm *RoomManager) handleCompetitiveResult(ctx context.Context, roomID string, scores map[string]int64, payload map[string]interface{}) {
	uids, _ := rm.Engine.Repo.PlayerUIDs(ctx, roomID)
	if len(uids) != 2 {
		log.Printf("[RoomManager] competitive room %s has %d players, expected 2", roomID, len(uids))
		return
	}

	p1UID, p2UID := uids[0], uids[1]
	p1Score, p2Score := scores[p1UID], scores[p2UID]

	// Fetch current ratings from MongoDB
	p1User, err := data.GetUserByUID(ctx, p1UID)
	if err != nil {
		log.Printf("[RoomManager] Failed to get user %s: %v", p1UID, err)
		return
	}
	p2User, err := data.GetUserByUID(ctx, p2UID)
	if err != nil {
		log.Printf("[RoomManager] Failed to get user %s: %v", p2UID, err)
		return
	}

	// Determine outcome
	var outcome float64
	var winnerUID string
	var p1Result, p2Result string

	if p1Score > p2Score {
		outcome = 1.0
		winnerUID = p1UID
		p1Result = "win"
		p2Result = "loss"
	} else if p2Score > p1Score {
		outcome = 0.0
		winnerUID = p2UID
		p1Result = "loss"
		p2Result = "win"
	} else {
		outcome = 0.5
		winnerUID = ""
		p1Result = "draw"
		p2Result = "draw"
	}

	// Compute new ELO ratings
	newP1Rating, newP2Rating := ELOResult(p1User.Rating, p2User.Rating, outcome)

	// Update MongoDB
	_ = data.UpdateRating(ctx, p1UID, newP1Rating, p1Result)
	_ = data.UpdateRating(ctx, p2UID, newP2Rating, p2Result)

	// Save match history
	_ = data.SaveMatchHistory(ctx, models.MatchHistory{
		RoomID:              roomID,
		Player1UID:          p1UID,
		Player2UID:          p2UID,
		Player1Score:        p1Score,
		Player2Score:        p2Score,
		Player1RatingBefore: p1User.Rating,
		Player1RatingAfter:  newP1Rating,
		Player2RatingBefore: p2User.Rating,
		Player2RatingAfter:  newP2Rating,
		WinnerUID:           winnerUID,
		StartedAt:           time.Now(),
		FinishedAt:          time.Now(),
	})

	// Enrich payload with ELO details
	names, _ := data.GetUsernamesByUIDs(ctx, []string{p1UID, p2UID})
	winnerName := ""
	if winnerUID != "" {
		winnerName = names[winnerUID]
	}

	payload["elo"] = map[string]interface{}{
		"winner":      winnerUID,
		"winner_name": winnerName,
		p1UID: map[string]interface{}{
			"username":      names[p1UID],
			"rating_before": p1User.Rating,
			"rating_after":  newP1Rating,
			"rating_change": newP1Rating - p1User.Rating,
		},
		p2UID: map[string]interface{}{
			"username":      names[p2UID],
			"rating_before": p2User.Rating,
			"rating_after":  newP2Rating,
			"rating_change": newP2Rating - p2User.Rating,
		},
	}

	log.Printf("[RoomManager] Competitive match %s: %s(%d→%d) vs %s(%d→%d), winner=%s",
		roomID, p1UID, p1User.Rating, newP1Rating, p2UID, p2User.Rating, newP2Rating, winnerUID)
}

// GetActiveRoomsList returns a snapshot of all active room info for the rooms browser.
func (rm *RoomManager) GetActiveRoomsList(ctx context.Context) []ActiveRoomListEntry {
	rm.Mu.RLock()
	roomIDs := make([]string, 0, len(rm.Streams))
	roomCounts := make(map[string]int, len(rm.Streams))
	for id, clients := range rm.Streams {
		roomIDs = append(roomIDs, id)
		roomCounts[id] = len(clients)
	}
	rm.Mu.RUnlock()

	var entries []ActiveRoomListEntry
	for _, roomID := range roomIDs {
		state, err := rm.Engine.Repo.GetRoomState(ctx, roomID)
		if err != nil {
			continue
		}
		entries = append(entries, ActiveRoomListEntry{
			RoomID:      roomID,
			RoomCode:    state.RoomCode,
			ModeID:      state.ModeID,
			RoomType:    string(state.RoomType),
			Phase:       string(state.Phase),
			PlayerCount: roomCounts[roomID],
			MaxPlayers:  state.MaxPlayers,
			IsPublic:    state.IsPublic,
		})
	}
	return entries
}

// ActiveRoomListEntry is used to list rooms for the rooms browser.
type ActiveRoomListEntry struct {
	RoomID      string `json:"room_id"`
	RoomCode    string `json:"room_code"`
	ModeID      string `json:"mode_id"`
	RoomType    string `json:"room_type"`
	Phase       string `json:"phase"`
	PlayerCount int    `json:"player_count"`
	MaxPlayers  int    `json:"max_players"`
	IsPublic    bool   `json:"is_public"`
}

// FindRoomByCode scans active rooms and returns the room ID matching a short code.
func (rm *RoomManager) FindRoomByCode(ctx context.Context, code string) (string, error) {
	rm.Mu.RLock()
	roomIDs := make([]string, 0, len(rm.Streams))
	for id := range rm.Streams {
		roomIDs = append(roomIDs, id)
	}
	rm.Mu.RUnlock()

	for _, roomID := range roomIDs {
		state, err := rm.Engine.Repo.GetRoomState(ctx, roomID)
		if err != nil {
			continue
		}
		if state.RoomCode == code {
			return roomID, nil
		}
	}
	return "", errors.New("room not found")
}
