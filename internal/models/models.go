// Package models defines all shared data types for the GeoNerd application.
//
// This is the single source of truth for:
// - MongoDB document schemas (User, MatchHistory)
// - WebSocket message types (WSMessage, WSResponse)
// - Client connection state
// - Game-related DTOs
package models

import (
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ---------------------------------------------------------------------------
// Country data (used by data/countries_data.go and catalogs)
// ---------------------------------------------------------------------------

// Country is a canonical country entry used across the application.
type Country struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// ---------------------------------------------------------------------------
// MongoDB documents
// ---------------------------------------------------------------------------

// User is the persistent user profile stored in MongoDB.
type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UID       string             `bson:"uid" json:"uid"` // Firebase UID or dev UID
	Username  string             `bson:"username" json:"username"`
	Email     string             `bson:"email,omitempty" json:"email,omitempty"`
	AvatarURL string             `bson:"avatar_url,omitempty" json:"avatar_url,omitempty"`

	// ELO rating for competitive mode. Starts at 1200.
	Rating int `bson:"rating" json:"rating"`

	// Competitive stats
	CompWins   int `bson:"comp_wins" json:"comp_wins"`
	CompLosses int `bson:"comp_losses" json:"comp_losses"`
	CompDraws  int `bson:"comp_draws" json:"comp_draws"`

	// Practice streaks per mode: mode_id -> best streak
	BestStreaks map[string]int `bson:"best_streaks,omitempty" json:"best_streaks,omitempty"`

	// Total practice score (all-time)
	PracticeScore int64 `bson:"practice_score" json:"practice_score"`

	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

// MatchHistory records a completed competitive match for auditing.
type MatchHistory struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	RoomID     string             `bson:"room_id" json:"room_id"`
	Player1UID string             `bson:"player1_uid" json:"player1_uid"`
	Player2UID string             `bson:"player2_uid" json:"player2_uid"`

	Player1Score int64 `bson:"player1_score" json:"player1_score"`
	Player2Score int64 `bson:"player2_score" json:"player2_score"`

	Player1RatingBefore int `bson:"player1_rating_before" json:"player1_rating_before"`
	Player1RatingAfter  int `bson:"player1_rating_after" json:"player1_rating_after"`
	Player2RatingBefore int `bson:"player2_rating_before" json:"player2_rating_before"`
	Player2RatingAfter  int `bson:"player2_rating_after" json:"player2_rating_after"`

	WinnerUID string `bson:"winner_uid" json:"winner_uid"` // empty string = draw

	StartedAt  time.Time `bson:"started_at" json:"started_at"`
	FinishedAt time.Time `bson:"finished_at" json:"finished_at"`
}

// LeaderboardRow is a single row returned by leaderboard queries.
type LeaderboardRow struct {
	Rank     int    `json:"rank"`
	UID      string `json:"uid"`
	Username string `json:"username"`
	Rating   int    `json:"rating"`
}

// ---------------------------------------------------------------------------
// WebSocket client
// ---------------------------------------------------------------------------

// Client represents a connected WebSocket user.
type Client struct {
	ID       string          `json:"-"` // UID (Firebase or dev)
	Username string          `json:"-"` // display name
	Conn     *websocket.Conn `json:"-"` // underlying WS connection
	Send     chan []byte     `json:"-"` // outbound message channel
	RoomCode string          `json:"-"` // current room (empty = not in room)
	InQueue  string          `json:"-"` // game mode queued for (empty = not queued)
}

// ---------------------------------------------------------------------------
// WebSocket messages
// ---------------------------------------------------------------------------

// WSMessage is the canonical inbound message from a client.
type WSMessage struct {
	Type    string          `json:"type"`
	Game    string          `json:"game,omitempty"`
	RoomID  string          `json:"room_id,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// WSResponse is the canonical outbound message to clients.
type WSResponse struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// AnswerSubmissionPayload is the client-sent answer payload.
type AnswerSubmissionPayload struct {
	QuestionIndex int    `json:"question_index"`
	Answer        string `json:"answer"`
}

// ChatPayload is the client-sent chat message payload.
type ChatPayload struct {
	Message string `json:"message"`
}
