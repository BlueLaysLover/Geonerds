package ws

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/geonerd"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

type WSClient struct {
	Client *models.Client
}

// ReadPump reads messages from the WebSocket and dispatches them.
func (c *WSClient) ReadPump() {
	defer func() {
		GlobalConnectionHub.Unregister <- c.Client
	}()

	c.Client.Conn.SetReadLimit(4096)
	_ = c.Client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Client.Conn.SetPongHandler(func(string) error {
		return c.Client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	})

	for {
		_, message, err := c.Client.Conn.ReadMessage()
		if err != nil {
			break
		}
		if c.Client.ID == "" {
			continue
		}

		var msg models.WSMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("[WS] Invalid message from %s: %v", c.Client.ID, err)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

		switch msg.Type {

		case "start_practice":
			c.handleStartPractice(ctx, msg)

		case "join_matchmaking":
			c.handleJoinMatchmaking(ctx, msg)

		case "leave_matchmaking":
			c.handleLeaveMatchmaking(ctx, msg)

		case "join_competitive":
			c.handleJoinCompetitive(ctx)

		case "answer":
			c.handleAnswer(ctx, msg)

		case "chat":
			c.handleChat(ctx, msg)

		case "create_room":
			c.handleCreateRoom(ctx, msg)

		case "join_room":
			c.handleJoinRoom(ctx, msg)

		case "join_room_code":
			c.handleJoinRoomCode(ctx, msg)

		case "leave_room":
			c.handleLeaveRoom(ctx)

		case "toggle_ready":
			c.handleToggleReady(ctx)

		default:
			log.Printf("[WS] Unknown message type from %s: %s", c.Client.ID, msg.Type)
		}

		cancel()
	}
}

func (c *WSClient) handleStartPractice(ctx context.Context, msg models.WSMessage) {
	if c.Client.RoomCode != "" {
		c.sendResponse("error", nil, "already in a room")
		return
	}
	if c.Client.InQueue != "" {
		c.sendResponse("error", nil, "already in queue")
		return
	}

	var payload struct {
		ModeID string `json:"mode_id"`
	}
	if err := json.Unmarshal(msg.Payload, &payload); err != nil || payload.ModeID == "" {
		c.sendResponse("error", nil, "mode_id required")
		return
	}

	// Create a solo, non-public practice room
	state, err := GlobalRoomManager.Engine.CreateCustomRoom(ctx, c.Client.ID, payload.ModeID, false, 1)
	if err != nil {
		c.sendResponse("error", nil, "failed to create practice room: "+err.Error())
		return
	}

	GlobalRoomManager.AddClientToRoom(state.RoomID, c.Client)

	c.sendResponse("ROOM_JOINED", map[string]interface{}{
		"room_id":            state.RoomID,
		"room_code":          state.RoomCode,
		"room_type":          string(state.RoomType),
		"mode_id":            state.ModeID,
		"role":               "player",
		"phase":              "lobby",
		"questions_per_game": state.QuestionsPerGame,
	}, "")

	// Immediately start the game — no lobby wait
	if err := GlobalRoomManager.StartGame(state.RoomID); err != nil {
		log.Printf("[WS] Failed to auto-start practice room %s: %v", state.RoomID, err)
		c.sendResponse("error", nil, "failed to start practice: "+err.Error())
		return
	}

	log.Printf("[WS] Solo practice started for %s: room=%s mode=%s", c.Client.ID, state.RoomID, payload.ModeID)
}

func (c *WSClient) handleJoinMatchmaking(ctx context.Context, msg models.WSMessage) {
	if c.Client.RoomCode != "" {
		c.sendResponse("error", nil, "already in a room")
		return
	}
	if c.Client.InQueue != "" {
		c.sendResponse("error", nil, "already in queue")
		return
	}

	game := msg.Game
	if game == "" {
		c.sendResponse("error", nil, "game mode required")
		return
	}

	if err := GlobalMatchmakerHub.Enqueue(ctx, game, c.Client); err != nil {
		c.sendResponse("error", nil, "failed to join queue")
		return
	}

	c.sendResponse("QUEUE_JOINED", map[string]string{
		"game": game,
	}, "")
}

func (c *WSClient) handleLeaveMatchmaking(ctx context.Context, msg models.WSMessage) {
	if c.Client.InQueue == "" {
		return
	}

	game := msg.Game
	if game == "" {
		game = c.Client.InQueue
	}

	_ = GlobalMatchmakerHub.Dequeue(ctx, game, c.Client)
	c.sendResponse("QUEUE_LEFT", map[string]string{
		"game": game,
	}, "")
}

func (c *WSClient) handleJoinCompetitive(ctx context.Context) {
	if c.Client.RoomCode != "" {
		c.sendResponse("error", nil, "already in a room")
		return
	}
	if c.Client.InQueue != "" {
		c.sendResponse("error", nil, "already in queue")
		return
	}

	if err := GlobalMatchmakerHub.Enqueue(ctx, "competitive", c.Client); err != nil {
		c.sendResponse("error", nil, "failed to join competitive queue")
		return
	}

	c.sendResponse("QUEUE_JOINED", map[string]string{
		"game": "competitive",
	}, "")
}

func (c *WSClient) handleAnswer(ctx context.Context, msg models.WSMessage) {
	if c.Client.RoomCode == "" {
		c.sendResponse("error", nil, "not in a room")
		return
	}

	var payload models.AnswerSubmissionPayload
	if err := json.Unmarshal(msg.Payload, &payload); err != nil {
		c.sendResponse("error", nil, "invalid answer payload")
		return
	}

	sub := geonerd.AnswerSubmission{
		UID:           c.Client.ID,
		RoomID:        c.Client.RoomCode,
		QuestionIndex: payload.QuestionIndex,
		Answer:        payload.Answer,
	}

	GlobalRoomManager.HandleAnswer(ctx, sub, c.Client)
}

func (c *WSClient) sendResponse(msgType string, payload interface{}, errMsg string) {
	resp := models.WSResponse{Type: msgType, Payload: payload, Error: errMsg}
	data, err := json.Marshal(resp)
	if err != nil {
		return
	}
	select {
	case c.Client.Send <- data:
	default:
	}
}

func (c *WSClient) handleChat(ctx context.Context, msg models.WSMessage) {
	_ = ctx
	if c.Client.RoomCode == "" {
		c.sendResponse("error", nil, "not in a room")
		return
	}

	var payload models.ChatPayload
	if err := json.Unmarshal(msg.Payload, &payload); err != nil || payload.Message == "" {
		c.sendResponse("error", nil, "invalid chat payload")
		return
	}

	// Truncate message to 200 chars
	message := payload.Message
	if len(message) > 200 {
		message = message[:200]
	}

	// Broadcast to room
	GlobalRoomManager.BroadcastToRoom(c.Client.RoomCode, "CHAT_MESSAGE", map[string]interface{}{
		"uid":      c.Client.ID,
		"username": c.Client.Username,
		"message":  message,
		"ts":       time.Now().UnixMilli(),
	})
}

func (c *WSClient) handleCreateRoom(ctx context.Context, msg models.WSMessage) {
	if c.Client.RoomCode != "" {
		c.sendResponse("error", nil, "already in a room")
		return
	}
	if c.Client.InQueue != "" {
		c.sendResponse("error", nil, "already in queue")
		return
	}

	var payload struct {
		ModeID   string `json:"mode_id"`
		IsPublic bool   `json:"is_public"`
	}
	if err := json.Unmarshal(msg.Payload, &payload); err != nil || payload.ModeID == "" {
		c.sendResponse("error", nil, "mode_id required")
		return
	}

	state, err := GlobalRoomManager.Engine.CreateCustomRoom(ctx, c.Client.ID, payload.ModeID, payload.IsPublic, 0)
	if err != nil {
		c.sendResponse("error", nil, "failed to create room: "+err.Error())
		return
	}

	GlobalRoomManager.AddClientToRoom(state.RoomID, c.Client)

	c.sendResponse("ROOM_CREATED", map[string]interface{}{
		"room_id":            state.RoomID,
		"room_code":          state.RoomCode,
		"room_type":          string(state.RoomType),
		"mode_id":            state.ModeID,
		"questions_per_game": state.QuestionsPerGame,
		"is_public":          state.IsPublic,
		"max_players":        state.MaxPlayers,
	}, "")

	log.Printf("[WS] Room created by %s: %s (code=%s, mode=%s, public=%v)",
		c.Client.ID, state.RoomID, state.RoomCode, state.ModeID, state.IsPublic)
}

func (c *WSClient) handleJoinRoomCode(ctx context.Context, msg models.WSMessage) {
	if c.Client.RoomCode != "" {
		c.sendResponse("error", nil, "already in a room")
		return
	}

	// Rate limit room code attempts to prevent brute-force (10 per 60s per user)
	allowed, _, _ := GlobalRoomManager.Engine.RateLimiter.Allow(ctx, c.Client.ID, "join_room_code", 10, 60)
	if !allowed {
		c.sendResponse("error", nil, "too many join attempts, please wait")
		return
	}

	var payload struct {
		RoomCode string `json:"room_code"`
	}
	if err := json.Unmarshal(msg.Payload, &payload); err != nil || payload.RoomCode == "" {
		c.sendResponse("error", nil, "room_code required")
		return
	}

	roomID, err := GlobalRoomManager.FindRoomByCode(ctx, payload.RoomCode)
	if err != nil {
		c.sendResponse("error", nil, "room not found with that code")
		return
	}

	// Reuse the existing join logic
	state, err := GlobalRoomManager.GetRoomState(ctx, roomID)
	if err != nil {
		c.sendResponse("error", nil, "room not found")
		return
	}

	if state.Phase == geonerd.RoomPhaseLobby || state.Phase == geonerd.RoomPhaseBetweenRounds {
		if _, err := GlobalRoomManager.Engine.JoinRoom(ctx, roomID, c.Client.ID); err != nil {
			c.sendResponse("error", nil, "cannot join room: "+err.Error())
			return
		}
		GlobalRoomManager.AddClientToRoom(roomID, c.Client)
		c.sendResponse("ROOM_JOINED", map[string]interface{}{
			"room_id":   roomID,
			"room_code": state.RoomCode,
			"mode_id":   state.ModeID,
			"room_type": string(state.RoomType),
			"phase":     string(state.Phase),
			"role":      "player",
		}, "")
		GlobalRoomManager.BroadcastToRoom(roomID, "PLAYER_JOINED", map[string]interface{}{
			"uid":      c.Client.ID,
			"username": c.Client.Username,
		})
	} else if state.Phase == geonerd.RoomPhaseInRound {
		GlobalRoomManager.AddClientToRoom(roomID, c.Client)
		c.sendResponse("ROOM_JOINED", map[string]interface{}{
			"room_id":   roomID,
			"room_code": state.RoomCode,
			"mode_id":   state.ModeID,
			"room_type": string(state.RoomType),
			"phase":     string(state.Phase),
			"role":      "spectator",
		}, "")
	} else {
		c.sendResponse("error", nil, "room is not joinable")
	}
}

func (c *WSClient) handleJoinRoom(ctx context.Context, msg models.WSMessage) {
	if c.Client.RoomCode != "" {
		c.sendResponse("error", nil, "already in a room")
		return
	}

	roomID := msg.RoomID
	if roomID == "" {
		// Try to extract from payload
		var payload struct {
			RoomID string `json:"room_id"`
		}
		if err := json.Unmarshal(msg.Payload, &payload); err == nil {
			roomID = payload.RoomID
		}
	}

	if roomID == "" {
		c.sendResponse("error", nil, "room_id required")
		return
	}

	state, err := GlobalRoomManager.GetRoomState(ctx, roomID)
	if err != nil {
		c.sendResponse("error", nil, "room not found")
		return
	}

	if state.Phase == geonerd.RoomPhaseLobby || state.Phase == geonerd.RoomPhaseBetweenRounds {
		// Player can join as a participant
		if _, err := GlobalRoomManager.Engine.JoinRoom(ctx, roomID, c.Client.ID); err != nil {
			c.sendResponse("error", nil, "cannot join room: "+err.Error())
			return
		}
		GlobalRoomManager.AddClientToRoom(roomID, c.Client)
		c.sendResponse("ROOM_JOINED", map[string]interface{}{
			"room_id":   roomID,
			"room_code": state.RoomCode,
			"mode_id":   state.ModeID,
			"room_type": string(state.RoomType),
			"phase":     string(state.Phase),
			"role":      "player",
		}, "")
		GlobalRoomManager.BroadcastToRoom(roomID, "PLAYER_JOINED", map[string]interface{}{
			"uid":      c.Client.ID,
			"username": c.Client.Username,
		})
	} else if state.Phase == geonerd.RoomPhaseInRound {
		// Spectator mode: add to room stream but don't add to Redis players
		GlobalRoomManager.AddClientToRoom(roomID, c.Client)
		c.sendResponse("ROOM_JOINED", map[string]interface{}{
			"room_id":   roomID,
			"room_code": state.RoomCode,
			"mode_id":   state.ModeID,
			"room_type": string(state.RoomType),
			"phase":     string(state.Phase),
			"role":      "spectator",
		}, "")
	} else {
		c.sendResponse("error", nil, "room is not joinable")
	}
}

func (c *WSClient) handleToggleReady(ctx context.Context) {
	_ = ctx
	if c.Client.RoomCode == "" {
		c.sendResponse("error", nil, "not in a room")
		return
	}
	isReady := GlobalRoomManager.ToggleReady(c.Client.RoomCode, c.Client.ID)
	log.Printf("[WS] Player %s toggled ready=%v in room %s", c.Client.ID, isReady, c.Client.RoomCode)
}

func (c *WSClient) handleLeaveRoom(ctx context.Context) {
	if c.Client.RoomCode == "" {
		return
	}
	roomID := c.Client.RoomCode

	// For practice rooms (solo), also clean up the Redis room state immediately
	// since no one else needs it.
	state, err := GlobalRoomManager.GetRoomState(ctx, roomID)
	if err == nil && state.RoomType == geonerd.RoomTypePractice {
		_ = GlobalRoomManager.Engine.CleanupRoom(ctx, roomID)
	}

	GlobalRoomManager.RemoveClientFromRoom(roomID, c.Client.ID)
	GlobalRoomManager.BroadcastToRoom(roomID, "PLAYER_LEFT", map[string]interface{}{
		"uid":      c.Client.ID,
		"username": c.Client.Username,
	})
	c.sendResponse("ROOM_LEFT", map[string]string{"room_id": roomID}, "")
}

// WritePump writes messages to the WebSocket with periodic pings.
func (c *WSClient) WritePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.Client.Conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.Client.Send:
			if !ok {
				_ = c.Client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			_ = c.Client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Client.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			_ = c.Client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
