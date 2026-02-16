package geonerd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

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

	if maxPlayers <= 0 {
		maxPlayers = e.Config.MaxPlayers
	}

	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return RoomState{}, err
	}

	state := RoomState{
		RoomID:           uuid.NewString(),
		ModeID:           modeID,
		HostUID:          hostUID,
		Phase:            RoomPhaseLobby,
		QuestionsPerGame: e.Config.QuestionsPerGame,
		MaxPlayers:       maxPlayers,
		CreatedAtMs:      nowMs,
		LastActivityMs:   nowMs,
	}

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
	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return err
	}
	state.LastActivityMs = nowMs

	if err := e.Repo.UpdateRoomState(ctx, state, e.Config.RoomTTLSeconds); err != nil {
		return err
	}

	players, err := e.Repo.PlayerUIDs(ctx, roomID)
	if err != nil {
		return err
	}

	// Initialize player state and generate their first question.
	// Each player progresses independently by question index.
	for _, uid := range players {
		if err := e.Repo.InitPlayerState(ctx, roomID, uid, nowMs, e.Config.RoomTTLSeconds); err != nil {
			return err
		}
		if _, err := e.generatePlayerQuestion(ctx, state, uid, 0, nowMs); err != nil {
			return err
		}
	}

	return nil
}

// SubmitAnswer validates and scores a player's answer.
func (e *Engine) SubmitAnswer(ctx context.Context, submission AnswerSubmission) (AnswerRecord, error) {
	state, err := e.Repo.GetRoomState(ctx, submission.RoomID)
	if err != nil {
		return AnswerRecord{}, err
	}
	if state.Phase != RoomPhaseInRound {
		return AnswerRecord{}, errors.New("room not accepting answers")
	}

	playerState, err := e.Repo.GetPlayerState(ctx, submission.RoomID, submission.UID)
	if err != nil {
		return AnswerRecord{}, err
	}
	if playerState.Finished {
		return AnswerRecord{}, errors.New("player already finished")
	}
	if submission.QuestionIndex != playerState.QuestionIndex {
		return AnswerRecord{}, errors.New("player question mismatch")
	}

	playerQuestion, err := e.Repo.GetPlayerQuestion(ctx, submission.RoomID, submission.UID)
	if err != nil {
		return AnswerRecord{}, err
	}
	if playerQuestion.QuestionIndex != playerState.QuestionIndex {
		return AnswerRecord{}, errors.New("player question mismatch")
	}

	mode, err := e.Modes.MustGet(playerQuestion.ModeID)
	if err != nil {
		return AnswerRecord{}, err
	}

	question := Question{
		ID:          playerQuestion.QuestionID,
		ModeID:      playerQuestion.ModeID,
		Payload:     json.RawMessage(playerQuestion.PayloadJSON),
		AnswerKey:   playerQuestion.AnswerKey,
		Difficulty:  playerQuestion.Difficulty,
		TimeLimitMs: playerQuestion.TimeLimitMs,
	}

	// Server-authoritative timing based on Redis time.
	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return AnswerRecord{}, err
	}

	timedOut := playerQuestion.DeadlineMs > 0 && nowMs > playerQuestion.DeadlineMs
	correct := false
	normalizedAnswer := ""
	if !timedOut {
		correct, normalizedAnswer = mode.Validate(question, submission.Answer)
	}

	responseTime := nowMs - playerQuestion.CreatedAtMs
	if responseTime < 0 {
		responseTime = 0
	}

	streak := playerState.Streak

	scoreBreakdown := ComputeScore(ScoreInput{
		Correct:        correct,
		ResponseTimeMs: responseTime,
		TimeLimitMs:    playerQuestion.TimeLimitMs,
		Difficulty:     playerQuestion.Difficulty,
		Streak:         streak,
		ModeWeight:     mode.ScoreWeight(playerQuestion.Difficulty),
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

	newStreak := 0
	if correct {
		newStreak = streak + 1
	}
	newQuestionIndex := playerState.QuestionIndex + 1
	finished := newQuestionIndex >= state.QuestionsPerGame

	result, err := e.Repo.SubmitAnswer(ctx, SubmitAnswerArgs{
		RoomID:           submission.RoomID,
		UID:              submission.UID,
		QuestionIndex:    playerState.QuestionIndex,
		AnswerJSON:       string(payload),
		ScoreDelta:       answerRecord.ScoreDelta,
		NowMs:            nowMs,
		NewStreak:        newStreak,
		NewQuestionIndex: newQuestionIndex,
		Finished:         finished,
	})
	if err != nil {
		return AnswerRecord{}, err
	}
	if !result.Accepted {
		return AnswerRecord{}, fmt.Errorf("answer rejected: %s", result.Reason)
	}

	// Update leaderboards asynchronously via pipeline.
	_ = e.Repo.UpdateLeaderboards(ctx, submission.UID, answerRecord.ScoreDelta, submission.RoomID, e.Config.DailyLeaderboardTTLSeconds)

	// If the player finished, check whether the room is complete.
	if finished {
		_ = e.maybeCompleteRoom(ctx, submission.RoomID)
	}

	return answerRecord, nil
}

// GetActiveQuestion returns the current question for a player, generating one if needed.
//
// If the stored question has timed out, it is scored as incorrect and a new
// question is generated automatically.
func (e *Engine) GetActiveQuestion(ctx context.Context, roomID, uid string) (PlayerQuestion, error) {
	state, err := e.Repo.GetRoomState(ctx, roomID)
	if err != nil {
		return PlayerQuestion{}, err
	}
	if state.Phase != RoomPhaseInRound {
		return PlayerQuestion{}, errors.New("room not active")
	}

	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return PlayerQuestion{}, err
	}

	playerState, err := e.Repo.GetPlayerState(ctx, roomID, uid)
	if err != nil {
		if err == redis.Nil {
			if err := e.Repo.InitPlayerState(ctx, roomID, uid, nowMs, e.Config.RoomTTLSeconds); err != nil {
				return PlayerQuestion{}, err
			}
			playerState = PlayerState{RoomID: roomID, UID: uid, QuestionIndex: 0}
		} else {
			return PlayerQuestion{}, err
		}
	}
	if playerState.Finished {
		return PlayerQuestion{}, errors.New("player already finished")
	}

	playerQuestion, err := e.Repo.GetPlayerQuestion(ctx, roomID, uid)
	if err != nil && err != redis.Nil {
		return PlayerQuestion{}, err
	}

	if err == nil {
		if playerQuestion.QuestionIndex != playerState.QuestionIndex {
			_ = e.Repo.ClearPlayerQuestion(ctx, roomID, uid)
		} else if playerQuestion.DeadlineMs > 0 && nowMs > playerQuestion.DeadlineMs {
			// Auto-timeout: score as incorrect and advance.
			_, submitErr := e.SubmitAnswer(ctx, AnswerSubmission{
				UID:           uid,
				RoomID:        roomID,
				QuestionIndex: playerState.QuestionIndex,
				Answer:        "",
			})
			if submitErr != nil && !isDuplicateError(submitErr) {
				return PlayerQuestion{}, submitErr
			}
			// Fetch updated player state after timeout scoring.
			playerState, err = e.Repo.GetPlayerState(ctx, roomID, uid)
			if err != nil {
				return PlayerQuestion{}, err
			}
			if playerState.Finished {
				return PlayerQuestion{}, errors.New("player already finished")
			}
		} else {
			return playerQuestion, nil
		}
	}

	return e.generatePlayerQuestion(ctx, state, uid, playerState.QuestionIndex, nowMs)
}

// CleanupRoom deletes all Redis keys associated with a room.
func (e *Engine) CleanupRoom(ctx context.Context, roomID string) error {
	return e.Repo.DeleteRoom(ctx, roomID)
}

// generatePlayerQuestion creates and stores a new question for a player.
func (e *Engine) generatePlayerQuestion(ctx context.Context, state RoomState, uid string, questionIndex int, nowMs int64) (PlayerQuestion, error) {
	mode, err := e.Modes.MustGet(state.ModeID)
	if err != nil {
		return PlayerQuestion{}, err
	}

	difficulty := difficultyForQuestion(questionIndex, state.QuestionsPerGame)
	question, err := mode.Generate(ctx, difficulty)
	if err != nil {
		return PlayerQuestion{}, err
	}

	createdAt := nowMs
	if createdAt == 0 {
		createdAt, err = e.Repo.NowMs(ctx)
		if err != nil {
			return PlayerQuestion{}, err
		}
	}

	playerQuestion := PlayerQuestion{
		RoomID:        state.RoomID,
		UID:           uid,
		QuestionIndex: questionIndex,
		QuestionID:    question.ID,
		ModeID:        question.ModeID,
		PayloadJSON:   string(question.Payload),
		AnswerKey:     question.AnswerKey,
		Difficulty:    question.Difficulty,
		TimeLimitMs:   question.TimeLimitMs,
		DeadlineMs:    createdAt + question.TimeLimitMs,
		CreatedAtMs:   createdAt,
	}

	if err := e.Repo.StorePlayerQuestion(ctx, playerQuestion, e.Config.AnswerTTLSeconds); err != nil {
		return PlayerQuestion{}, err
	}

	return playerQuestion, nil
}

// maybeCompleteRoom marks the room completed if all players have finished.
func (e *Engine) maybeCompleteRoom(ctx context.Context, roomID string) error {
	total, err := e.Repo.PlayerCount(ctx, roomID)
	if err != nil {
		return err
	}
	if total == 0 {
		return nil
	}

	finished, err := e.Repo.FinishedCount(ctx, roomID)
	if err != nil {
		return err
	}
	if finished < total {
		return nil
	}

	state, err := e.Repo.GetRoomState(ctx, roomID)
	if err != nil {
		return err
	}
	if state.Phase == RoomPhaseCompleted {
		return nil
	}

	state.Phase = RoomPhaseCompleted
	state.LastActivityMs, _ = e.Repo.NowMs(ctx)
	return e.Repo.UpdateRoomState(ctx, state, e.Config.RoomTTLSeconds)
}

// difficultyForQuestion scales difficulty as the player progresses.
func difficultyForQuestion(questionIndex int, totalRounds int) float64 {
	if totalRounds <= 0 {
		return 1.0
	}
	difficulty := 1.0 + (float64(questionIndex) / math.Max(1, float64(totalRounds)))
	if difficulty < 0.5 {
		return 0.5
	}
	if difficulty > 2.0 {
		return 2.0
	}
	return difficulty
}

// isDuplicateError checks for duplicate or already-advanced answer errors from Lua scripts.
func isDuplicateError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "duplicate") || strings.Contains(msg, "question_mismatch") || strings.Contains(msg, "round_mismatch")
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
