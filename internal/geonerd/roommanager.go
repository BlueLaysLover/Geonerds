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

	// Ready-up system
	ReadyPlayers  map[string]map[string]bool // RoomID -> UID -> ready
	CountdownStop map[string]chan struct{}   // RoomID -> stop channel for active countdown

	// GameOverProcessed tracks rooms where HandleGameOver has already run.
	// Prevents double ELO computation if multiple goroutines race to complete.
	GameOverProcessed map[string]bool
}

func NewRoomManager(engine *Engine) *RoomManager {
	return &RoomManager{
		Engine:            engine,
		Streams:           make(map[string]map[string]*models.Client),
		ReadyPlayers:      make(map[string]map[string]bool),
		CountdownStop:     make(map[string]chan struct{}),
		GameOverProcessed: make(map[string]bool),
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
	if clients, ok := rm.Streams[roomID]; ok {
		if client, found := clients[uid]; found {
			client.RoomCode = "" // clear so the client can join/create again
		}
		delete(clients, uid)
		if len(clients) == 0 {
			delete(rm.Streams, roomID)
		}
	}
	// Remove from ready set
	if ready, ok := rm.ReadyPlayers[roomID]; ok {
		delete(ready, uid)
		if len(ready) == 0 {
			delete(rm.ReadyPlayers, roomID)
		}
	}
	// Cancel any active countdown (player left)
	if stopCh, ok := rm.CountdownStop[roomID]; ok {
		close(stopCh)
		delete(rm.CountdownStop, roomID)
	}
	rm.Mu.Unlock()

	// Broadcast updated ready state
	rm.broadcastReadyState(roomID)
}

// HandleCompetitiveDisconnect handles an instant competitive disconnect penalty.
// The disconnected player gets -10 rating, the opponent gets +5, and the game ends immediately.
func (rm *RoomManager) HandleCompetitiveDisconnect(ctx context.Context, roomID string, disconnectedUID string) {
	// Mark all players as finished so the room completes
	uids, err := rm.Engine.Repo.PlayerUIDs(ctx, roomID)
	if err != nil {
		log.Printf("[RoomManager] HandleCompetitiveDisconnect: failed to get player UIDs for room %s: %v", roomID, err)
		return
	}
	for _, uid := range uids {
		_ = rm.Engine.Repo.MarkPlayerFinished(ctx, roomID, uid)
	}

	// Transition room to completed
	completed, err := rm.Engine.CheckRoomCompletion(ctx, roomID)
	if err != nil {
		log.Printf("[RoomManager] HandleCompetitiveDisconnect: completion check error: %v", err)
		return
	}
	if !completed {
		log.Printf("[RoomManager] HandleCompetitiveDisconnect: room %s did not complete (already completed?)", roomID)
		return
	}

	// Apply disconnect penalty instead of normal ELO
	// Disconnected player: -10, Opponent: +5
	var opponentUID string
	for _, uid := range uids {
		if uid != disconnectedUID {
			opponentUID = uid
			break
		}
	}

	if opponentUID == "" {
		log.Printf("[RoomManager] HandleCompetitiveDisconnect: no opponent found in room %s", roomID)
		// Still run HandleGameOver for cleanup, but skip penalty
		rm.HandleGameOver(ctx, roomID)
		return
	}

	// Fetch current ratings
	disconnectedUser, err := data.GetUserByUID(ctx, disconnectedUID)
	if err != nil {
		log.Printf("[RoomManager] HandleCompetitiveDisconnect: failed to get user %s: %v", disconnectedUID, err)
		rm.HandleGameOver(ctx, roomID)
		return
	}
	opponentUser, err := data.GetUserByUID(ctx, opponentUID)
	if err != nil {
		log.Printf("[RoomManager] HandleCompetitiveDisconnect: failed to get user %s: %v", opponentUID, err)
		rm.HandleGameOver(ctx, roomID)
		return
	}

	newDisconnectedRating := disconnectedUser.Rating - 10
	if newDisconnectedRating < 0 {
		newDisconnectedRating = 0
	}
	newOpponentRating := opponentUser.Rating + 5

	// Update MongoDB ratings
	_ = data.UpdateRating(ctx, disconnectedUID, newDisconnectedRating, "loss")
	_ = data.UpdateRating(ctx, opponentUID, newOpponentRating, "win")

	// Get scores and names for game over payload
	scores, _ := rm.Engine.GetRoomScores(ctx, roomID)
	names, _ := data.GetUsernamesByUIDs(ctx, []string{disconnectedUID, opponentUID})

	type ScoreEntry struct {
		UID      string `json:"uid"`
		Username string `json:"username"`
		Score    int64  `json:"score"`
	}

	var scoreboard []ScoreEntry
	for uid, score := range scores {
		scoreboard = append(scoreboard, ScoreEntry{UID: uid, Username: names[uid], Score: score})
	}

	state, _ := rm.Engine.Repo.GetRoomState(ctx, roomID)

	gameOverPayload := map[string]interface{}{
		"room_id":          roomID,
		"room_type":        string(state.RoomType),
		"scoreboard":       scoreboard,
		"names":            names,
		"disconnect":       true,
		"disconnected_uid": disconnectedUID,
		"elo": map[string]interface{}{
			"winner":      opponentUID,
			"winner_name": names[opponentUID],
			disconnectedUID: map[string]interface{}{
				"username":      names[disconnectedUID],
				"rating_before": disconnectedUser.Rating,
				"rating_after":  newDisconnectedRating,
				"rating_change": newDisconnectedRating - disconnectedUser.Rating,
			},
			opponentUID: map[string]interface{}{
				"username":      names[opponentUID],
				"rating_before": opponentUser.Rating,
				"rating_after":  newOpponentRating,
				"rating_change": newOpponentRating - opponentUser.Rating,
			},
		},
	}

	// Mark GameOverProcessed so HandleGameOver won't double-process
	rm.Mu.Lock()
	rm.GameOverProcessed[roomID] = true
	rm.Mu.Unlock()

	rm.BroadcastToRoom(roomID, "GAME_OVER", gameOverPayload)

	// Save match history
	_ = data.SaveMatchHistory(ctx, models.MatchHistory{
		RoomID:              roomID,
		Player1UID:          disconnectedUID,
		Player2UID:          opponentUID,
		Player1Score:        scores[disconnectedUID],
		Player2Score:        scores[opponentUID],
		Player1RatingBefore: disconnectedUser.Rating,
		Player1RatingAfter:  newDisconnectedRating,
		Player2RatingBefore: opponentUser.Rating,
		Player2RatingAfter:  newOpponentRating,
		WinnerUID:           opponentUID,
		StartedAt:           time.Now(),
		FinishedAt:          time.Now(),
	})

	// Schedule cleanup
	go func() {
		time.Sleep(30 * time.Second)
		_ = rm.Engine.CleanupRoom(context.Background(), roomID)
		rm.Mu.Lock()
		delete(rm.Streams, roomID)
		delete(rm.GameOverProcessed, roomID)
		rm.Mu.Unlock()
	}()

	log.Printf("[RoomManager] Competitive disconnect: %s disconnected from room %s. %s(%d→%d) %s(%d→%d)",
		disconnectedUID, roomID,
		disconnectedUID, disconnectedUser.Rating, newDisconnectedRating,
		opponentUID, opponentUser.Rating, newOpponentRating)
}

// ToggleReady toggles a player's ready state and checks if countdown should start.
func (rm *RoomManager) ToggleReady(roomID string, uid string) bool {
	rm.Mu.Lock()
	if _, ok := rm.ReadyPlayers[roomID]; !ok {
		rm.ReadyPlayers[roomID] = make(map[string]bool)
	}
	// Toggle
	rm.ReadyPlayers[roomID][uid] = !rm.ReadyPlayers[roomID][uid]
	if !rm.ReadyPlayers[roomID][uid] {
		delete(rm.ReadyPlayers[roomID], uid)
	}
	isReady := rm.ReadyPlayers[roomID][uid]

	// Check if all conditions met for countdown
	playerCount := 0
	if clients, ok := rm.Streams[roomID]; ok {
		playerCount = len(clients)
	}
	readyCount := len(rm.ReadyPlayers[roomID])
	allReady := playerCount >= 2 && readyCount >= playerCount

	// If someone unreadied, cancel active countdown
	if !allReady {
		if stopCh, ok := rm.CountdownStop[roomID]; ok {
			close(stopCh)
			delete(rm.CountdownStop, roomID)
		}
	}
	rm.Mu.Unlock()

	// Broadcast updated ready state
	rm.broadcastReadyState(roomID)

	// Start countdown if all ready
	if allReady {
		rm.startLobbyCountdown(roomID)
	}

	return isReady
}

// HandlePlayerDisconnect handles a player disconnecting (cancels countdown, removes ready).
func (rm *RoomManager) HandlePlayerDisconnect(roomID string, uid string) {
	rm.Mu.Lock()
	if ready, ok := rm.ReadyPlayers[roomID]; ok {
		delete(ready, uid)
	}
	// Cancel countdown
	if stopCh, ok := rm.CountdownStop[roomID]; ok {
		close(stopCh)
		delete(rm.CountdownStop, roomID)
	}
	rm.Mu.Unlock()

	rm.broadcastReadyState(roomID)
}

// broadcastReadyState sends the current ready state to all clients in the room.
func (rm *RoomManager) broadcastReadyState(roomID string) {
	rm.Mu.RLock()
	ready := make(map[string]bool)
	if r, ok := rm.ReadyPlayers[roomID]; ok {
		for uid, v := range r {
			ready[uid] = v
		}
	}
	playerCount := 0
	playerNames := make(map[string]string) // UID -> username
	if clients, ok := rm.Streams[roomID]; ok {
		playerCount = len(clients)
		for uid, client := range clients {
			playerNames[uid] = client.Username
		}
	}
	rm.Mu.RUnlock()

	readyCount := 0
	for _, v := range ready {
		if v {
			readyCount++
		}
	}

	rm.BroadcastToRoom(roomID, "READY_STATE", map[string]interface{}{
		"ready_players": ready,
		"player_names":  playerNames,
		"ready_count":   readyCount,
		"player_count":  playerCount,
		"all_ready":     playerCount >= 2 && readyCount >= playerCount,
	})
}

// startLobbyCountdown starts a 10-second countdown. If not cancelled, starts the game.
func (rm *RoomManager) startLobbyCountdown(roomID string) {
	rm.Mu.Lock()
	// Cancel any existing countdown first
	if stopCh, ok := rm.CountdownStop[roomID]; ok {
		close(stopCh)
	}
	stopCh := make(chan struct{})
	rm.CountdownStop[roomID] = stopCh
	rm.Mu.Unlock()

	go func() {
		for i := 10; i > 0; i-- {
			select {
			case <-stopCh:
				// Countdown cancelled
				rm.BroadcastToRoom(roomID, "LOBBY_COUNTDOWN", map[string]interface{}{
					"seconds":   0,
					"cancelled": true,
				})
				log.Printf("[RoomManager] Countdown cancelled for room %s", roomID)
				return
			case <-time.After(1 * time.Second):
				rm.BroadcastToRoom(roomID, "LOBBY_COUNTDOWN", map[string]interface{}{
					"seconds":   i - 1,
					"cancelled": false,
				})
			}
		}

		// Countdown finished — start the game
		rm.Mu.Lock()
		delete(rm.CountdownStop, roomID)
		rm.Mu.Unlock()

		if err := rm.StartGame(roomID); err != nil {
			log.Printf("[RoomManager] Failed to start game after countdown for room %s: %v", roomID, err)
			rm.BroadcastToRoom(roomID, "error", map[string]string{
				"message": "failed to start game: " + err.Error(),
			})
		} else {
			log.Printf("[RoomManager] Game started after countdown for room %s", roomID)
		}
	}()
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

	// Set a room-level deadline (safety net for competitive/finite games).
	// Practice/infinite rooms (QuestionsPerGame == 0) have no deadline —
	// they are cleaned up when the player leaves.
	if state.QuestionsPerGame > 0 {
		deadline := nowMs + int64(state.QuestionsPerGame)*15000 + 60000
		_ = rm.Engine.Repo.SetRoomDeadline(ctx, roomID, deadline)
	}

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
// Guarded: only runs once per room to prevent double ELO computation.
func (rm *RoomManager) HandleGameOver(ctx context.Context, roomID string) {
	rm.Mu.Lock()
	if rm.GameOverProcessed[roomID] {
		rm.Mu.Unlock()
		log.Printf("[RoomManager] HandleGameOver already processed for room %s, skipping", roomID)
		return
	}
	rm.GameOverProcessed[roomID] = true
	rm.Mu.Unlock()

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
		delete(rm.GameOverProcessed, roomID)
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

// HandleDueRoomsWithGameOver pops expired rooms and, for competitive rooms that
// are still in_round, triggers HandleGameOver so ELO is computed and scores are
// broadcast. This is a safety net for games where the disconnect timeout didn't
// fire (e.g. both players disconnected).
func (rm *RoomManager) HandleDueRoomsWithGameOver(ctx context.Context, limit int64) ([]string, error) {
	dueRooms, err := rm.Engine.Repo.PopDueRooms(ctx, limit)
	if err != nil {
		return nil, err
	}

	closed := make([]string, 0, len(dueRooms))
	for _, roomID := range dueRooms {
		state, err := rm.Engine.Repo.GetRoomState(ctx, roomID)
		if err != nil {
			continue
		}

		if state.Phase == RoomPhaseInRound {
			// Mark all unfinished players as finished
			uids, _ := rm.Engine.Repo.PlayerUIDs(ctx, roomID)
			for _, uid := range uids {
				_ = rm.Engine.Repo.MarkPlayerFinished(ctx, roomID, uid)
			}
			// Transition to completed
			state.Phase = RoomPhaseCompleted
			state.LastActivityMs, _ = rm.Engine.Repo.NowMs(ctx)
			_ = rm.Engine.Repo.UpdateRoomState(ctx, state, rm.Engine.Config.RoomTTLSeconds)
			_ = rm.Engine.Repo.ClearRoomDeadline(ctx, roomID)

			// Fire game over (computes ELO, broadcasts scores)
			rm.HandleGameOver(ctx, roomID)
		} else {
			state.Phase = RoomPhaseCompleted
			state.LastActivityMs, _ = rm.Engine.Repo.NowMs(ctx)
			_ = rm.Engine.Repo.UpdateRoomState(ctx, state, rm.Engine.Config.RoomTTLSeconds)
			_ = rm.Engine.Repo.ClearRoomDeadline(ctx, roomID)
		}

		closed = append(closed, roomID)
	}

	return closed, nil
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
