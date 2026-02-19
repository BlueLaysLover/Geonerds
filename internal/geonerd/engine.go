package geonerd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

// Engine orchestrates the GeoNerd game loop using Redis as shared state.
type Engine struct {
	// Rdb is the Redis client used for all state operations.
	Rdb *redis.Client
	// Repo provides the Redis persistence helpers and Lua scripts.
	Repo *RedisRepository

	// Modes stores the registered game modes.
	Modes *ModeRegistry
	// Config controls room sizes, TTLs, and question counts.
	Config EngineConfig
	// ScoreConfig configures the scoring algorithm.
	ScoreConfig ScoreConfig
}

// NewEngine constructs a fully wired engine with default modes and catalogs.
func NewEngine(rdb *redis.Client, config EngineConfig) *Engine {
	repo := NewRedisRepository(rdb)
	modes := NewModeRegistry()
	catalog := NewCountryCatalogFromData()

	modes.Register(&FlagMode{Catalog: catalog, RNG: NewRNG()})
	modes.Register(&CapitalMode{Countries: catalog, Capitals: NewCapitalCatalog(), RNG: NewRNG()})
	modes.Register(&MapMode{Countries: catalog, Regions: NewMapRegionCatalog(), RNG: NewRNG()})

	if config.QuestionsPerGame == 0 {
		config = DefaultEngineConfig()
	}
	// this ensures that engine always run with valid config , 0 questions par playable state nahi hoga

	return &Engine{
		Rdb:         rdb,
		Repo:        repo,
		Modes:       modes,
		Config:      config,
		ScoreConfig: DefaultScoreConfig(),
	}
}

// CreateRoom creates a new room and registers the host as the first player.
func (e *Engine) CreateRoom(ctx context.Context, hostUID, modeID string, maxPlayers int) (RoomState, error) {
	if hostUID == "" {
		return RoomState{}, errors.New("host uid required")
	}

	if _, err := e.Modes.MustGet(modeID); err != nil {
		return RoomState{}, err
	}

	// if maxPlayers parameter is weird , fall back to the default
	if maxPlayers <= 0 {
		maxPlayers = e.Config.MaxPlayers
	}

	//time.Now() cannot be used because the backend servers may have different clocks , and Game Time = Redis Time obviously
	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return RoomState{}, err
	}

	state := RoomState{
		RoomID:  uuid.NewString(),
		ModeID:  modeID,
		HostUID: hostUID,
		Phase:   RoomPhaseLobby,
		// RoundIndex:       0, well each player will have their own round index , so no need of this here
		QuestionsPerGame: e.Config.QuestionsPerGame,
		MaxPlayers:       maxPlayers,
		CreatedAtMs:      nowMs,
		LastActivityMs:   nowMs,
	}
	// phase is the highlevel cycle of the room , like lobby , countdown , question , GameOver etc

	if err := e.Repo.CreateRoom(ctx, state, hostUID, e.Config.RoomTTLSeconds); err != nil {
		return RoomState{}, err
	}

	return state, nil
}

// JoinRoom adds a player to an existing room.
func (e *Engine) JoinRoom(ctx context.Context, roomID, uid string) (RoomState, error) {
	if roomID == "" || uid == "" {
		return RoomState{}, errors.New("room id and uid required")
	}

	state, err := e.Repo.GetRoomState(ctx, roomID)
	if err != nil {
		return RoomState{}, err
	}

	if state.Phase != RoomPhaseLobby {
		return RoomState{}, errors.New("room not joinable")
	}

	playerCount, err := e.Repo.PlayerCount(ctx, roomID)
	if err != nil {
		return RoomState{}, err
	}
	if playerCount >= int64(state.MaxPlayers) {
		return RoomState{}, errors.New("room is full")
	}

	if err := e.Repo.AddPlayer(ctx, roomID, uid, e.Config.RoomTTLSeconds); err != nil {
		return RoomState{}, err
	}

	state.LastActivityMs, _ = e.Repo.NowMs(ctx)
	_ = e.Repo.UpdateRoomActivity(ctx, roomID, state.LastActivityMs)

	return state, nil
}

// SetReady marks a player as ready and starts the game if all are ready.
func (e *Engine) SetReady(ctx context.Context, roomID, uid string) (bool, error) {
	if err := e.Repo.SetReady(ctx, roomID, uid, e.Config.RoomTTLSeconds); err != nil {
		return false, err
	}

	playerCount, readyCount, err := e.Repo.PlayerAndReadyCounts(ctx, roomID)
	if err != nil {
		return false, err
	}

	// Start the game only when every player is ready.
	if playerCount > 0 && playerCount == readyCount {
		if err := e.StartGame(ctx, roomID); err != nil {
			return false, err
		}
		return true, nil
	}

	return false, nil
}

// StartGame transitions the room into the first round.
func (e *Engine) StartGame(ctx context.Context, roomID string) error {
	state, err := e.Repo.GetRoomState(ctx, roomID)
	if err != nil {
		return err
	}

	if state.Phase != RoomPhaseLobby {
		return errors.New("room not in lobby state")
	}

	state.Phase = RoomPhaseInRound

	if err := e.Repo.UpdateRoomState(ctx, state, e.Config.RoomTTLSeconds); err != nil {
		return err
	}

	_, err = e.StartRound(ctx, roomID)
	return err
}

// StartRound generates a new question and schedules its deadline.
func (e *Engine) StartRound(ctx context.Context, roomID string) (RoundRecord, error) {
	state, err := e.Repo.GetRoomState(ctx, roomID)
	if err != nil {
		return RoundRecord{}, err
	}

	mode, err := e.Modes.MustGet(state.ModeID)
	if err != nil {
		return RoundRecord{}, err
	}

	// Difficulty scales slowly as rounds advance.
	difficulty := 1.0 + (float64(1) / math.Max(1, float64(state.QuestionsPerGame)))
	difficulty = math.Min(2.0, math.Max(0.5, difficulty))

	question, err := mode.Generate(ctx, difficulty)
	if err != nil {
		return RoundRecord{}, err
	}

	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return RoundRecord{}, err
	}

	round := RoundRecord{
		RoomID:      roomID,
		QuestionID:  question.ID,
		ModeID:      question.ModeID,
		PayloadJSON: string(question.Payload),
		AnswerKey:   question.AnswerKey,
		Difficulty:  question.Difficulty,
		TimeLimitMs: question.TimeLimitMs,
		DeadlineMs:  nowMs + question.TimeLimitMs,
		CreatedAtMs: nowMs,
	}

	if err := e.Repo.StoreRound(ctx, round, e.Config.AnswerTTLSeconds); err != nil {
		return RoundRecord{}, err
	}

	if err := e.Repo.SetRoomDeadline(ctx, roomID, round.DeadlineMs); err != nil {
		return RoundRecord{}, err
	}

	return round, nil
}

// SubmitAnswer validates and scores a player's answer.
func (e *Engine) SubmitAnswer(ctx context.Context, submission AnswerSubmission) (AnswerRecord, error) {
	state, err := e.Repo.GetRoomState(ctx, submission.RoomID)
	// state := RoomState{
	// 	RoomID:           data["room_id"],
	// 	ModeID:           data["mode_id"],
	// 	HostUID:          data["host_uid"],
	// 	Phase:            RoomPhase(data["phase"]),
	// 	QuestionsPerGame: parseInt(data["questions_per_game"]),
	// 	MaxPlayers:       parseInt(data["max_players"]),
	// 	CreatedAtMs:      parseInt64(data["created_at_ms"]),
	// 	LastActivityMs:   parseInt64(data["last_activity_ms"]),
	// }

	if state.Phase != RoomPhaseInRound {
		return AnswerRecord{}, errors.New("round not accepting answers")
	}
	if err != nil {
		return AnswerRecord{}, err
	}
	// Lua will handle the verification ig , there is no RoundIndex now .
	// if state.Phase != RoomPhaseInRound || state.RoundIndex != submission.QuestionIndex {
	// 	return AnswerRecord{}, errors.New("round not accepting answers")
	// }

	playerQuestion, err := e.Repo.GetPlayerQuestion(ctx, submission.RoomID, submission.UID)
	if err != nil {
		return AnswerRecord{}, err
	}

	// Verify that the submission is for the current question.
	if playerQuestion.QuestionIndex != submission.QuestionIndex {
		return AnswerRecord{}, errors.New("question index mismatch")
	}

	//

	round, err := e.Repo.GetRound(ctx, submission.RoomID)
	if err != nil {
		return AnswerRecord{}, err
	}

	mode, err := e.Modes.MustGet(playerQuestion.ModeID)
	if err != nil {
		return AnswerRecord{}, err
	}

	question := Question{
		ID:          round.QuestionID,
		ModeID:      round.ModeID,
		Payload:     json.RawMessage(round.PayloadJSON),
		AnswerKey:   round.AnswerKey,
		Difficulty:  round.Difficulty,
		TimeLimitMs: round.TimeLimitMs,
	}

	// Server-authoritative timing based on Redis time.
	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return AnswerRecord{}, err
	}

	if round.DeadlineMs > 0 && nowMs > round.DeadlineMs {
		return AnswerRecord{}, errors.New("round deadline elapsed")
	}

	correct, normalizedAnswer := mode.Validate(question, submission.Answer)

	responseTime := nowMs - round.CreatedAtMs
	if responseTime < 0 {
		responseTime = 0
	}

	streak := e.Repo.GetStreak(ctx, submission.RoomID, submission.UID)

	scoreBreakdown := ComputeScore(ScoreInput{
		Correct:        correct,
		ResponseTimeMs: responseTime,
		TimeLimitMs:    round.TimeLimitMs,
		Difficulty:     round.Difficulty,
		Streak:         streak,
		ModeWeight:     mode.ScoreWeight(round.Difficulty),
	}, e.ScoreConfig)

	answerRecord := AnswerRecord{
		UID:            submission.UID,
		Answer:         normalizedAnswer,
		Correct:        correct,
		ResponseTimeMs: responseTime,
		ScoreDelta:     scoreBreakdown.Total,
		AnsweredAtMs:   nowMs,
	}

	payload, err := json.Marshal(answerRecord)
	if err != nil {
		return AnswerRecord{}, err
	}

	result, err := e.Repo.SubmitAnswer(ctx, SubmitAnswerArgs{
		RoomID:        submission.RoomID,
		QuestionIndex: submission.QuestionIndex,
		UID:           submission.UID,
		AnswerJSON:    string(payload),
		ScoreDelta:    answerRecord.ScoreDelta,
		NowMs:         nowMs,
	})
	if err != nil {
		return AnswerRecord{}, err
	}
	if !result.Accepted {
		return AnswerRecord{}, fmt.Errorf("answer rejected: %s", result.Reason)
	}

	// Update streak only after the answer is accepted.
	newStreak := 0
	if correct {
		newStreak = streak + 1
	}
	_ = e.Repo.SetStreak(ctx, submission.RoomID, submission.UID, newStreak, e.Config.RoomTTLSeconds)

	// Update leaderboards asynchronously via pipeline.
	_ = e.Repo.UpdateLeaderboards(ctx, submission.UID, answerRecord.ScoreDelta, submission.RoomID, e.Config.DailyLeaderboardTTLSeconds)

	return answerRecord, nil
}

// CloseRound ends the active round and advances the room state.
func (e *Engine) CloseRound(ctx context.Context, roomID string) (RoomState, error) {
	state, err := e.Repo.GetRoomState(ctx, roomID)
	if err != nil {
		return RoomState{}, err
	}

	if state.Phase != RoomPhaseInRound {
		return RoomState{}, errors.New("no active round to close")
	}

	state.Phase = RoomPhaseBetweenRounds
	state.LastActivityMs, _ = e.Repo.NowMs(ctx)

	if err := e.Repo.UpdateRoomState(ctx, state, e.Config.RoomTTLSeconds); err != nil {
		return RoomState{}, err
	}

	// Remove the deadline entry now that the round is closed.
	_ = e.Repo.ClearRoomDeadline(ctx, roomID)

	playerCount, err := e.Repo.PlayerCount(ctx, roomID)
	if err != nil {
		return RoomState{}, err
	}

	finishedCount, err := e.Repo.FinishedCount(ctx, roomID)
	if err != nil {
		return RoomState{}, err
	}
	if finishedCount >= playerCount && playerCount > 0 {
		state.Phase = RoomPhaseCompleted
		state.LastActivityMs, _ = e.Repo.NowMs(ctx)

		if err := e.Repo.UpdateRoomState(ctx, state, e.Config.RoomTTLSeconds); err != nil {
			return RoomState{}, err
		}

		// Clean up any room-level deadlines
		_ = e.Repo.ClearRoomDeadline(ctx, roomID)
	}

	return state, nil
}

// NextRound advances to the next round if the game is not finished.
// LEGACY , NOW per player question advancement
// func (e *Engine) NextRound(ctx context.Context, roomID string) (RoundRecord, error) {
// 	state, err := e.Repo.GetRoomState(ctx, roomID)
// 	if err != nil {
// 		return RoundRecord{}, err
// 	}

// 	if state.Phase == RoomPhaseCompleted {
// 		return RoundRecord{}, errors.New("game already completed")
// 	}

// 	state.RoundIndex++
// 	state.Phase = RoomPhaseInRound

// 	if err := e.Repo.UpdateRoomState(ctx, state, e.Config.RoomTTLSeconds); err != nil {
// 		return RoundRecord{}, err
// 	}

// 	return e.StartRound(ctx, roomID, state.RoundIndex)
// }

// // CleanupRoom deletes all Redis keys associated with a room.

func (e *Engine) CleanupRoom(ctx context.Context, roomID string) error {
	return e.Repo.DeleteRoom(ctx, roomID)
}

// HandleDueRooms closes rounds whose deadlines have elapsed.
//
// This is meant to be called by a background worker that polls Redis.
func (e *Engine) HandleDueRooms(ctx context.Context, limit int64) ([]string, error) {
	dueRooms, err := e.Repo.PopDueRooms(ctx, limit)
	if err != nil {
		return nil, err
	}

	closed := make([]string, 0, len(dueRooms))
	for _, roomID := range dueRooms {
		if _, err := e.CloseRound(ctx, roomID); err == nil {
			closed = append(closed, roomID)
		}
	}

	return closed, nil
}

// GetRoomScores returns the room score hash as a map of uid -> score.
func (e *Engine) GetRoomScores(ctx context.Context, roomID string) (map[string]int64, error) {
	values, err := e.Rdb.HGetAll(ctx, RoomScoresKey(roomID)).Result()
	if err != nil {
		return nil, err
	}

	scores := make(map[string]int64, len(values))
	for uid, raw := range values {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			continue
		}
		scores[uid] = parsed
	}

	return scores, nil
}

// PublishRoomEvent broadcasts an event through Redis pub/sub.
func (e *Engine) PublishRoomEvent(ctx context.Context, roomID string, event RoomEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return e.Rdb.Publish(ctx, PubSubRoomChannel(roomID), payload).Err()
}
