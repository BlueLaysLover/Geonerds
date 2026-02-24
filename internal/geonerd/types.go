package geonerd

import (
	"encoding/json"
)

// RoomPhase represents the high-level lifecycle state of a room.
//
// Each phase has a clear meaning:
// - lobby: players are joining and marking ready.
// - in_round: a question is active and answers are accepted.
// - between_rounds: a round just ended and the next round is preparing.
// - completed: the game is finished and only summary data is available.
type RoomPhase string

const (
	// RoomPhaseLobby keeps the room open for joins and ready toggles.
	RoomPhaseLobby RoomPhase = "lobby"
	// RoomPhaseInRound means a round is active and the deadline is running.
	RoomPhaseInRound RoomPhase = "in_round"
	// RoomPhaseBetweenRounds means a round is closed and the next is pending.
	RoomPhaseBetweenRounds RoomPhase = "between_rounds"
	// RoomPhaseCompleted means the match ended and scores are final.
	RoomPhaseCompleted RoomPhase = "completed"
)

// EngineConfig controls server-side behavior for the GeoNerd engine.
//
// All time values are expressed in milliseconds so they can be stored
// directly in Redis without extra conversions.
type EngineConfig struct {
	// QuestionsPerGame is the number of rounds for a multiplayer match.
	QuestionsPerGame int
	// MaxPlayers is the hard cap on room size for matchmaking.
	MaxPlayers int
	// MinPlayers is the number of players to matchmake and create a room in lobby phase.
	MinPlayers int
	// RoomTTLSeconds is the expiry for all room keys after completion.
	RoomTTLSeconds int64
	// AnswerTTLSeconds is the expiry for stored answers after completion.
	AnswerTTLSeconds int64
	// PracticeTTLSeconds is the expiry for practice state after inactivity.
	PracticeTTLSeconds int64
	// DailyLeaderboardTTLSeconds is how long daily leaderboards remain.
	DailyLeaderboardTTLSeconds int64
}

// DefaultEngineConfig returns safe defaults that work for most environments.
func DefaultEngineConfig() EngineConfig {
	return EngineConfig{
		QuestionsPerGame:           15,
		MinPlayers:                 3,
		MaxPlayers:                 8,
		RoomTTLSeconds:             60 * 60,
		AnswerTTLSeconds:           60 * 60,
		PracticeTTLSeconds:         60 * 60 * 24,
		DailyLeaderboardTTLSeconds: 60 * 60 * 48,
	}
}

// RoomState is the authoritative room metadata stored in Redis.
//
// All fields are stored in a room hash and can be reconstructed even after
// a server crash.
type RoomState struct {
	// RoomID is the unique room identifier.
	RoomID string
	// ModeID is the registered game mode ID (flag, capital, map).
	ModeID string
	// HostUID is the creator and owner of the room.
	HostUID string
	// Phase is the current lifecycle phase.
	Phase RoomPhase
	// QuestionsPerGame is the total number of rounds for the match.
	QuestionsPerGame int
	// MaxPlayers is the room capacity.
	MaxPlayers int
	// CreatedAtMs is the creation timestamp in unix millis.
	CreatedAtMs int64
	// LastActivityMs tracks the last state mutation time in unix millis.
	LastActivityMs int64
}

// PlayerState tracks per-player progress inside a room.
//
// Each player has their own question index, score, and streak, which allows
// asynchronous progression without forcing all players to be on the same question.
type PlayerState struct {
	// RoomID identifies the parent room.
	RoomID string
	// UID is the Firebase user identifier.
	UID string
	// QuestionIndex is the 0-based question index for this player.
	QuestionIndex int
	// Score is the total accumulated score for the player in this room.
	Score int64
	// Streak is the current correct-answer streak.
	Streak int
	// Finished indicates the player completed all questions.
	Finished bool
	// LastActivityMs is the last time this player state was updated.
	LastActivityMs int64
}

// PlayerQuestion is the active question assigned to a player.
//
// It stores all data required for validation and timeouts without relying
// on shared room question indices.
type PlayerQuestion struct {
	// RoomID is the parent room ID.
	RoomID string
	// UID is the player identifier.
	UID string
	// QuestionIndex is the player's question index for this question.
	QuestionIndex int
	// QuestionID identifies the generated question.
	QuestionID string
	// ModeID is the mode that generated this question.
	ModeID string
	// PayloadJSON is the client payload serialized as JSON.
	PayloadJSON string
	// AnswerKey is the normalized correct answer used for validation.
	AnswerKey string
	// Difficulty is a numeric difficulty factor between 0.5 and 2.0.
	Difficulty float64
	// TimeLimitMs is the max allowed answer time.
	TimeLimitMs int64
	// DeadlineMs is the absolute deadline timestamp.
	DeadlineMs int64
	// CreatedAtMs is when the question was created.
	CreatedAtMs int64
}

// RoundRecord represents the room-scoped round data stored in Redis.
// Legacy: the active GeoNerd flow uses per-player questions instead.
type RoundRecord struct {
	// RoomID owns this round.
	RoomID string
	// RoundIndex is the 0-based index.
	// RoundIndex int , there is no round index in new flow now
	// QuestionID identifies the generated question.
	QuestionID string
	// ModeID is the mode that generated this question.
	ModeID string
	// PayloadJSON is the client payload serialized as JSON.
	PayloadJSON string
	// AnswerKey is the normalized correct answer used for validation.
	AnswerKey string
	// Difficulty is a numeric difficulty factor between 0.5 and 2.0.
	Difficulty float64
	// TimeLimitMs is the max allowed answer time.
	TimeLimitMs int64
	// DeadlineMs is the absolute deadline timestamp.
	DeadlineMs int64
	// CreatedAtMs is when the round started.
	CreatedAtMs int64
}

// Question is the in-memory representation used by modes during generation.
type Question struct {
	// ID is a unique identifier for the question.
	ID string
	// ModeID is the mode that produced the question.
	ModeID string
	// Payload is the JSON object sent to clients.
	Payload json.RawMessage
	// AnswerKey is the normalized correct answer.
	AnswerKey string
	// Difficulty is a numeric difficulty factor between 0.5 and 2.0.
	Difficulty float64
	// TimeLimitMs is the max allowed answer time.
	TimeLimitMs int64
	// GeneratedAtMs is the creation timestamp in unix millis.
	GeneratedAtMs int64
}

// AnswerSubmission is the untrusted payload sent by the client.
type AnswerSubmission struct {
	// UID is the authenticated user identifier from Firebase.
	UID string
	// RoomID is the room the answer is for.
	RoomID string
	// QuestionIndex is the question the player is answering.
	QuestionIndex int
	// Answer is the raw answer string (country code, name, or option index).
	Answer string
	// SentAtMs is the client send time, used only for analytics.
	SentAtMs int64
}

// AnswerRecord is the server-authoritative answer persisted in Redis.
type AnswerRecord struct {
	// UID is the player identifier.
	UID string
	// Answer is the normalized answer string.
	Answer string
	// Correct indicates whether the answer matched the server truth.
	Correct bool
	// ResponseTimeMs is the server-calculated response time.
	ResponseTimeMs int64
	// ScoreDelta is the points awarded for this answer.
	ScoreDelta int64
	// AnsweredAtMs is the server timestamp for the answer.
	AnsweredAtMs int64
}

// PracticeState stores the user's practice-mode progress in Redis.
type PracticeState struct {
	// UID is the player identifier.
	UID string
	// ModeID is the practice mode identifier.
	ModeID string
	// Score is the current practice score.
	Score int64
	// Streak is the current correct-answer streak.
	Streak int
	// LastQuestionID tracks the active practice question.
	LastQuestionID string
	// LastAnsweredAtMs is the last answer timestamp.
	LastAnsweredAtMs int64
	// TimerEnabled determines whether practice enforces time limits.
	TimerEnabled bool
	// TimeLimitMs is the optional timer limit for practice.
	TimeLimitMs int64
}

// PracticeOptions control practice session behavior.
type PracticeOptions struct {
	// ModeID selects which mode to use.
	ModeID string
	// TimerEnabled toggles time limits on or off.
	TimerEnabled bool
	// TimeLimitMs is the optional per-question time limit.
	TimeLimitMs int64
}

// RoomEvent is the canonical payload emitted to pub/sub and WebSocket clients.
type RoomEvent struct {
	// Type describes the event type (room_updated, round_started, etc).
	Type string `json:"type"`
	// RoomID identifies which room the event belongs to.
	RoomID string `json:"room_id"`
	// Payload carries the event-specific data.
	Payload json.RawMessage `json:"payload"`
}
