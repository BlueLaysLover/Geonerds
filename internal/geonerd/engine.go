package geonerd

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

// Engine orchestrates the GeoNerd game loop using Redis as shared state.
type Engine struct {
	Rdb         *redis.Client
	Repo        *RedisRepository
	Modes       *ModeRegistry
	Config      EngineConfig
	ScoreConfig ScoreConfig
	RateLimiter *RateLimiter
}

// NewEngine constructs a fully wired engine with default modes and catalogs.
func NewEngine(rdb *redis.Client, config EngineConfig) *Engine {
	repo := NewRedisRepository(rdb)
	modes := NewModeRegistry()
	catalog := NewCountryCatalogFromData()

	modes.Register(&FlagMode{Catalog: catalog, RNG: NewRNG()})
	modes.Register(&CapitalMode{Countries: catalog, Capitals: NewCapitalCatalog(), RNG: NewRNG()})
	// MapMode uses a curated subset of countries that render clearly on the 110m world map
	mapCatalog := NewMapCatalog()
	modes.Register(&MapMode{Countries: mapCatalog, RNG: NewRNG()})

	if config.QuestionsPerGame == 0 {
		config = DefaultEngineConfig()
	}

	return &Engine{
		Rdb:         rdb,
		Repo:        repo,
		Modes:       modes,
		Config:      config,
		ScoreConfig: DefaultScoreConfig(),
		RateLimiter: NewRateLimiter(rdb),
	}
}

// ---------------------------------------------------------------------------
// Short room code generation
// ---------------------------------------------------------------------------

const roomCodeChars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func generateShortCode() string {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	code := make([]byte, 5)
	for i := range code {
		code[i] = roomCodeChars[rng.Intn(len(roomCodeChars))]
	}
	return string(code)
}

// ---------------------------------------------------------------------------
// Room creation
// ---------------------------------------------------------------------------

// CreatePracticeRoom creates a practice room for a specific mode.
func (e *Engine) CreatePracticeRoom(ctx context.Context, hostUID, modeID string, maxPlayers int) (RoomState, error) {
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
		RoomCode:         generateShortCode(),
		RoomType:         RoomTypePractice,
		ModeID:           modeID,
		HostUID:          hostUID,
		Phase:            RoomPhaseLobby,
		QuestionsPerGame: 0, // 0 = infinite practice
		MaxPlayers:       maxPlayers,
		IsPublic:         true,
		CreatedAtMs:      nowMs,
		LastActivityMs:   nowMs,
	}

	if err := e.Repo.CreateRoom(ctx, state, hostUID, e.Config.RoomTTLSeconds); err != nil {
		return RoomState{}, err
	}
	return state, nil
}

// CreateCustomRoom creates a room with user-specified settings (mode, public/private).
func (e *Engine) CreateCustomRoom(ctx context.Context, hostUID, modeID string, isPublic bool, maxPlayers int) (RoomState, error) {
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
		RoomCode:         generateShortCode(),
		RoomType:         RoomTypePractice,
		ModeID:           modeID,
		HostUID:          hostUID,
		Phase:            RoomPhaseLobby,
		QuestionsPerGame: 0,
		MaxPlayers:       maxPlayers,
		IsPublic:         isPublic,
		CreatedAtMs:      nowMs,
		LastActivityMs:   nowMs,
	}

	if err := e.Repo.CreateRoom(ctx, state, hostUID, e.Config.RoomTTLSeconds); err != nil {
		return RoomState{}, err
	}
	return state, nil
}

// CreateCompetitiveRoom creates a 1v1 competitive room with mixed modes.
func (e *Engine) CreateCompetitiveRoom(ctx context.Context, player1UID, player2UID string) (RoomState, error) {
	if player1UID == "" || player2UID == "" {
		return RoomState{}, errors.New("both player UIDs required")
	}

	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return RoomState{}, err
	}

	state := RoomState{
		RoomID:           uuid.NewString(),
		RoomCode:         generateShortCode(),
		RoomType:         RoomTypeCompetitive,
		ModeID:           "competitive",
		HostUID:          player1UID,
		Phase:            RoomPhaseLobby,
		QuestionsPerGame: e.Config.CompetitiveQuestionsCount,
		MaxPlayers:       2,
		IsPublic:         false,
		CreatedAtMs:      nowMs,
		LastActivityMs:   nowMs,
	}

	if err := e.Repo.CreateRoom(ctx, state, player1UID, e.Config.RoomTTLSeconds); err != nil {
		return RoomState{}, err
	}

	// Add player2
	if err := e.Repo.AddPlayer(ctx, state.RoomID, player2UID, e.Config.RoomTTLSeconds); err != nil {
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

// ---------------------------------------------------------------------------
// Question generation — pre-loads all questions into Redis
// ---------------------------------------------------------------------------

// GenerateAndStoreQuestions generates questions for a room and stores them in Redis.
// For practice rooms: uses the room's mode.
// For competitive rooms: uses a mix of all registered modes.
func (e *Engine) GenerateAndStoreQuestions(ctx context.Context, roomID string) error {
	state, err := e.Repo.GetRoomState(ctx, roomID)
	if err != nil {
		return err
	}

	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return err
	}

	count := state.QuestionsPerGame
	if count == 0 {
		count = 20 // initial batch for infinite practice
	}
	var questions []string

	if state.RoomType == RoomTypeCompetitive {
		// Competitive: mix of all modes
		modeIDs := e.Modes.AllIDs()
		if len(modeIDs) == 0 {
			return errors.New("no modes registered")
		}
		rng := NewRNG()
		for i := 0; i < count; i++ {
			modeID := modeIDs[rng.Intn(len(modeIDs))]
			mode, _ := e.Modes.MustGet(modeID)
			q, err := mode.Generate(ctx, 1.0+float64(i)*0.05) // slowly ramp difficulty
			if err != nil {
				return err
			}
			stored := StoredQuestion{
				QuestionID:  q.ID,
				ModeID:      q.ModeID,
				PayloadJSON: string(q.Payload),
				AnswerKey:   q.AnswerKey,
				Difficulty:  q.Difficulty,
				TimeLimitMs: q.TimeLimitMs,
				CreatedAtMs: nowMs,
			}
			jsonData, err := json.Marshal(stored)
			if err != nil {
				return err
			}
			questions = append(questions, string(jsonData))
		}
	} else {
		// Practice: single mode
		mode, err := e.Modes.MustGet(state.ModeID)
		if err != nil {
			return err
		}
		for i := 0; i < count; i++ {
			q, err := mode.Generate(ctx, 1.0)
			if err != nil {
				return err
			}
			stored := StoredQuestion{
				QuestionID:  q.ID,
				ModeID:      q.ModeID,
				PayloadJSON: string(q.Payload),
				AnswerKey:   q.AnswerKey,
				Difficulty:  q.Difficulty,
				TimeLimitMs: q.TimeLimitMs,
				CreatedAtMs: nowMs,
			}
			jsonData, err := json.Marshal(stored)
			if err != nil {
				return err
			}
			questions = append(questions, string(jsonData))
		}
	}

	return e.Repo.StoreRoomQuestions(ctx, roomID, questions, int(e.Config.RoomTTLSeconds))
}

// AppendQuestions generates additional questions for a room and appends them to Redis.
// Used for infinite practice mode.
func (e *Engine) AppendQuestions(ctx context.Context, roomID string, count int) error {
	state, err := e.Repo.GetRoomState(ctx, roomID)
	if err != nil {
		return err
	}

	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return err
	}

	mode, err := e.Modes.MustGet(state.ModeID)
	if err != nil {
		return err
	}

	var questions []string
	for i := 0; i < count; i++ {
		q, err := mode.Generate(ctx, 1.0)
		if err != nil {
			return err
		}
		stored := StoredQuestion{
			QuestionID:  q.ID,
			ModeID:      q.ModeID,
			PayloadJSON: string(q.Payload),
			AnswerKey:   q.AnswerKey,
			Difficulty:  q.Difficulty,
			TimeLimitMs: q.TimeLimitMs,
			CreatedAtMs: nowMs,
		}
		jsonData, err := json.Marshal(stored)
		if err != nil {
			return err
		}
		questions = append(questions, string(jsonData))
	}

	return e.Repo.AppendRoomQuestions(ctx, roomID, questions, int(e.Config.RoomTTLSeconds))
}

// GetClientQuestion retrieves a question by index and strips the answer key.
func (e *Engine) GetClientQuestion(ctx context.Context, roomID string, index int) (*ClientQuestion, error) {
	raw, err := e.Repo.GetQuestionAtIndex(ctx, roomID, index)
	if err != nil {
		return nil, err
	}

	var stored StoredQuestion
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return nil, err
	}

	return &ClientQuestion{
		Index:       index,
		ModeID:      stored.ModeID,
		Payload:     json.RawMessage(stored.PayloadJSON),
		TimeLimitMs: stored.TimeLimitMs,
		Difficulty:  stored.Difficulty,
	}, nil
}

// ---------------------------------------------------------------------------
// Answer submission with anti-cheat
// ---------------------------------------------------------------------------

// SubmitAnswer validates and scores a player's answer atomically.
func (e *Engine) SubmitAnswer(ctx context.Context, sub AnswerSubmission) (*AnswerResult, error) {
	// 1. Rate limit: max 15 answers per 5 seconds per player
	allowed, _, err := e.RateLimiter.Allow(ctx, sub.UID, "answer", 15, 5)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, errors.New("rate limited: too many answers")
	}

	// 2. Verify room is in round phase
	state, err := e.Repo.GetRoomState(ctx, sub.RoomID)
	if err != nil {
		return nil, err
	}
	if state.Phase != RoomPhaseInRound {
		return nil, errors.New("room not in round phase")
	}

	// 3. Verify player's current question index matches
	playerState, err := e.Repo.GetPlayerState(ctx, sub.RoomID, sub.UID)
	if err != nil {
		return nil, errors.New("player not found in room")
	}
	if playerState.Finished {
		return nil, errors.New("player already finished")
	}
	if playerState.QuestionIndex != sub.QuestionIndex {
		return nil, errors.New("question index mismatch: expected " +
			strconv.Itoa(playerState.QuestionIndex) + " got " + strconv.Itoa(sub.QuestionIndex))
	}

	// 4. Fetch the stored question (with answer key)
	raw, err := e.Repo.GetQuestionAtIndex(ctx, sub.RoomID, sub.QuestionIndex)
	if err != nil {
		return nil, errors.New("question not found at index " + strconv.Itoa(sub.QuestionIndex))
	}

	var stored StoredQuestion
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		return nil, err
	}

	// 5. Server time for scoring
	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return nil, err
	}

	responseTimeMs := nowMs - stored.CreatedAtMs
	if responseTimeMs < 0 {
		responseTimeMs = 0
	}

	// 6. Anti-cheat: reject impossibly fast answers
	if responseTimeMs < e.Config.AntiCheatMinResponseMs {
		log.Printf("[ANTI-CHEAT] uid=%s answered in %dms (min=%dms), flagged",
			sub.UID, responseTimeMs, e.Config.AntiCheatMinResponseMs)
		return nil, errors.New("answer submitted too quickly")
	}

	// 7. Validate answer
	normalized := strings.ToLower(strings.TrimSpace(sub.Answer))
	correct := normalized == strings.ToLower(strings.TrimSpace(stored.AnswerKey))

	// 8. Compute score
	mode, _ := e.Modes.MustGet(stored.ModeID)
	modeWeight := 1.0
	if mode != nil {
		modeWeight = mode.ScoreWeight(stored.Difficulty)
	}

	streak := playerState.Streak
	scoreBreakdown := ComputeScore(ScoreInput{
		Correct:        correct,
		ResponseTimeMs: responseTimeMs,
		TimeLimitMs:    stored.TimeLimitMs,
		Difficulty:     stored.Difficulty,
		Streak:         streak,
		ModeWeight:     modeWeight,
	}, e.ScoreConfig)

	newStreak := 0
	if correct {
		newStreak = streak + 1
	}

	newQuestionIndex := sub.QuestionIndex + 1
	finished := state.QuestionsPerGame > 0 && newQuestionIndex >= state.QuestionsPerGame

	newScore := playerState.Score + scoreBreakdown.Total

	// 9. Build answer record for Lua script
	answerJSON, err := json.Marshal(map[string]interface{}{
		"answer":           normalized,
		"correct":          correct,
		"correct_answer":   stored.AnswerKey,
		"response_time_ms": responseTimeMs,
		"score_delta":      scoreBreakdown.Total,
	})
	if err != nil {
		return nil, err
	}

	args := SubmitAnswerArgs{
		RoomID:           sub.RoomID,
		UID:              sub.UID,
		QuestionIndex:    sub.QuestionIndex,
		AnswerJSON:       string(answerJSON),
		ScoreDelta:       scoreBreakdown.Total,
		NowMs:            nowMs,
		NewStreak:        newStreak,
		NewQuestionIndex: newQuestionIndex,
		Finished:         finished,
	}

	result, err := e.Repo.SubmitAnswer(ctx, args)
	if err != nil {
		return nil, err
	}
	if !result.Accepted {
		return nil, errors.New("answer rejected: " + result.Reason)
	}

	return &AnswerResult{
		UID:            sub.UID,
		QuestionIndex:  sub.QuestionIndex,
		Answer:         normalized,
		CorrectAnswer:  stored.AnswerKey,
		Correct:        correct,
		ResponseTimeMs: responseTimeMs,
		ScoreDelta:     scoreBreakdown.Total,
		NewScore:       newScore,
		NewStreak:      newStreak,
		Finished:       finished,
	}, nil
}

// ---------------------------------------------------------------------------
// Room lifecycle helpers
// ---------------------------------------------------------------------------

// CheckRoomCompletion checks if all players are finished and transitions the room.
// Returns true only if the room was just transitioned from in_round → completed.
// If the room is already completed (e.g. another goroutine got here first), returns false.
func (e *Engine) CheckRoomCompletion(ctx context.Context, roomID string) (bool, error) {
	state, err := e.Repo.GetRoomState(ctx, roomID)
	if err != nil {
		return false, err
	}

	// Guard: only transition rooms that are still in_round.
	// This prevents double-HandleGameOver when multiple goroutines race.
	if state.Phase != RoomPhaseInRound {
		return false, nil
	}

	playerCount, err := e.Repo.PlayerCount(ctx, roomID)
	if err != nil {
		return false, err
	}
	finishedCount, err := e.Repo.FinishedCount(ctx, roomID)
	if err != nil {
		return false, err
	}

	if finishedCount >= playerCount && playerCount > 0 {
		state.Phase = RoomPhaseCompleted
		state.LastActivityMs, _ = e.Repo.NowMs(ctx)
		if err := e.Repo.UpdateRoomState(ctx, state, e.Config.RoomTTLSeconds); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}

// GetRoomScores returns uid -> score for all players in a room.
func (e *Engine) GetRoomScores(ctx context.Context, roomID string) (map[string]int64, error) {
	values, err := e.Rdb.HGetAll(ctx, RoomScoresKey(roomID)).Result()
	if err != nil {
		return nil, err
	}

	scores := make(map[string]int64, len(values))
	for uid, raw := range values {
		parsed, _ := strconv.ParseInt(raw, 10, 64)
		scores[uid] = parsed
	}
	return scores, nil
}

// CleanupRoom deletes all Redis keys associated with a room.
func (e *Engine) CleanupRoom(ctx context.Context, roomID string) error {
	return e.Repo.DeleteRoom(ctx, roomID)
}

// HandleDueRooms closes rounds whose deadlines have elapsed.
func (e *Engine) HandleDueRooms(ctx context.Context, limit int64) ([]string, error) {
	dueRooms, err := e.Repo.PopDueRooms(ctx, limit)
	if err != nil {
		return nil, err
	}

	closed := make([]string, 0, len(dueRooms))
	for _, roomID := range dueRooms {
		state, err := e.Repo.GetRoomState(ctx, roomID)
		if err != nil {
			continue
		}
		state.Phase = RoomPhaseCompleted
		state.LastActivityMs, _ = e.Repo.NowMs(ctx)
		_ = e.Repo.UpdateRoomState(ctx, state, e.Config.RoomTTLSeconds)
		_ = e.Repo.ClearRoomDeadline(ctx, roomID)
		closed = append(closed, roomID)
	}

	return closed, nil
}
