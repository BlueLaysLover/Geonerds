package geonerd

import (
	"encoding/json"
)

// ---------------------------------------------------------------------------
// Room lifecycle
// ---------------------------------------------------------------------------

// RoomPhase represents the high-level lifecycle state of a room.
type RoomPhase string

const (
	RoomPhaseLobby         RoomPhase = "lobby"
	RoomPhaseCountdown     RoomPhase = "countdown"
	RoomPhaseInRound       RoomPhase = "in_round"
	RoomPhaseBetweenRounds RoomPhase = "between_rounds"
	RoomPhaseCompleted     RoomPhase = "completed"
)

// RoomType distinguishes practice rooms from competitive 1v1.
type RoomType string

const (
	RoomTypePractice    RoomType = "practice"
	RoomTypeCompetitive RoomType = "competitive"
)

// ---------------------------------------------------------------------------
// Engine configuration
// ---------------------------------------------------------------------------

type EngineConfig struct {
	QuestionsPerGame           int
	CompetitiveQuestionsCount  int // questions per competitive 1v1 match
	MaxPlayers                 int // max for practice rooms
	MinPlayers                 int // min to start matchmaking for practice
	RoomTTLSeconds             int64
	AnswerTTLSeconds           int64
	PracticeTTLSeconds         int64
	DailyLeaderboardTTLSeconds int64
	CountdownSeconds           int   // lobby countdown before game starts
	AntiCheatMinResponseMs     int64 // answers faster than this are rejected
}

func DefaultEngineConfig() EngineConfig {
	return EngineConfig{
		QuestionsPerGame:           15,
		CompetitiveQuestionsCount:  20,
		MinPlayers:                 2,
		MaxPlayers:                 8,
		RoomTTLSeconds:             60 * 60,
		AnswerTTLSeconds:           60 * 60,
		PracticeTTLSeconds:         60 * 60 * 24,
		DailyLeaderboardTTLSeconds: 60 * 60 * 48,
		CountdownSeconds:           10,
		AntiCheatMinResponseMs:     300, // < 300ms is suspicious
	}
}

// ---------------------------------------------------------------------------
// Room state (stored in Redis)
// ---------------------------------------------------------------------------

type RoomState struct {
	RoomID           string    `json:"room_id"`
	RoomCode         string    `json:"room_code"` // short 5-char join code
	RoomType         RoomType  `json:"room_type"`
	ModeID           string    `json:"mode_id"` // for practice; "competitive" for competitive
	HostUID          string    `json:"host_uid"`
	Phase            RoomPhase `json:"phase"`
	QuestionsPerGame int       `json:"questions_per_game"`
	MaxPlayers       int       `json:"max_players"`
	IsPublic         bool      `json:"is_public"`
	CreatedAtMs      int64     `json:"created_at_ms"`
	LastActivityMs   int64     `json:"last_activity_ms"`
}

// ---------------------------------------------------------------------------
// Per-player state (stored in Redis per room)
// ---------------------------------------------------------------------------

type PlayerState struct {
	RoomID         string `json:"room_id"`
	UID            string `json:"uid"`
	QuestionIndex  int    `json:"question_index"`
	Score          int64  `json:"score"`
	Streak         int    `json:"streak"`
	Finished       bool   `json:"finished"`
	LastActivityMs int64  `json:"last_activity_ms"`
}

// ---------------------------------------------------------------------------
// Question types
// ---------------------------------------------------------------------------

// Question is the in-memory representation produced by modes.
type Question struct {
	ID            string          `json:"id"`
	ModeID        string          `json:"mode_id"`
	Payload       json.RawMessage `json:"payload"`
	AnswerKey     string          `json:"-"` // never sent to client
	Difficulty    float64         `json:"difficulty"`
	TimeLimitMs   int64           `json:"time_limit_ms"`
	GeneratedAtMs int64           `json:"generated_at_ms"`
}

// StoredQuestion is the server-side question record kept in Redis.
// It includes the answer key for validation.
type StoredQuestion struct {
	QuestionID  string  `json:"question_id"`
	ModeID      string  `json:"mode_id"`
	PayloadJSON string  `json:"payload_json"` // sent to client
	AnswerKey   string  `json:"answer_key"`   // server-only truth
	Difficulty  float64 `json:"difficulty"`
	TimeLimitMs int64   `json:"time_limit_ms"`
	CreatedAtMs int64   `json:"created_at_ms"`
}

// ClientQuestion is the sanitized question sent over WebSocket (no answer key).
type ClientQuestion struct {
	Index       int             `json:"index"`
	ModeID      string          `json:"mode_id"`
	Payload     json.RawMessage `json:"payload"`
	TimeLimitMs int64           `json:"time_limit_ms"`
	Difficulty  float64         `json:"difficulty"`
}

// ---------------------------------------------------------------------------
// Answer types
// ---------------------------------------------------------------------------

// AnswerSubmission is the untrusted payload from the client.
type AnswerSubmission struct {
	UID           string `json:"uid"`
	RoomID        string `json:"room_id"`
	QuestionIndex int    `json:"question_index"`
	Answer        string `json:"answer"`
	SentAtMs      int64  `json:"sent_at_ms"`
}

// AnswerResult is the server-authoritative answer result sent back to the client.
type AnswerResult struct {
	UID            string `json:"uid"`
	QuestionIndex  int    `json:"question_index"`
	Answer         string `json:"answer"`
	CorrectAnswer  string `json:"correct_answer"`
	Correct        bool   `json:"correct"`
	ResponseTimeMs int64  `json:"response_time_ms"`
	ScoreDelta     int64  `json:"score_delta"`
	NewScore       int64  `json:"new_score"`
	NewStreak      int    `json:"new_streak"`
	Finished       bool   `json:"finished"`
}

// ---------------------------------------------------------------------------
// Practice types
// ---------------------------------------------------------------------------

type PracticeOptions struct {
	ModeID       string `json:"mode_id"`
	TimerEnabled bool   `json:"timer_enabled"`
	TimeLimitMs  int64  `json:"time_limit_ms"`
}

// ---------------------------------------------------------------------------
// Room events (pub/sub and WebSocket broadcast)
// ---------------------------------------------------------------------------

type RoomEvent struct {
	Type    string      `json:"type"`
	RoomID  string      `json:"room_id"`
	Payload interface{} `json:"payload"`
}

// ---------------------------------------------------------------------------
// ELO rating
// ---------------------------------------------------------------------------

const DefaultELORating = 1200
const ELOKFactor = 32
