package geonerd

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisRepository encapsulates Redis access and Lua scripts for GeoNerd.
type RedisRepository struct {
	Rdb *redis.Client
}

func NewRedisRepository(rdb *redis.Client) *RedisRepository {
	return &RedisRepository{Rdb: rdb}
}

// NowMs returns the Redis server time in milliseconds.
func (r *RedisRepository) NowMs(ctx context.Context) (int64, error) {
	serverTime, err := r.Rdb.Time(ctx).Result()
	if err != nil {
		return 0, err
	}
	return serverTime.UnixMilli(), nil
}

// ---------------------------------------------------------------------------
// Room CRUD
// ---------------------------------------------------------------------------

func (r *RedisRepository) CreateRoom(ctx context.Context, state RoomState, hostUID string, ttlSeconds int64) error {
	if state.RoomID == "" {
		return errors.New("room id required")
	}

	roomKey := RoomKey(state.RoomID)
	pipe := r.Rdb.TxPipeline()

	pipe.HSet(ctx, roomKey, map[string]interface{}{
		"room_id":            state.RoomID,
		"room_code":          state.RoomCode,
		"room_type":          string(state.RoomType),
		"mode_id":            state.ModeID,
		"host_uid":           state.HostUID,
		"phase":              string(state.Phase),
		"questions_per_game": state.QuestionsPerGame,
		"max_players":        state.MaxPlayers,
		"is_public":          boolToStr(state.IsPublic),
		"created_at_ms":      state.CreatedAtMs,
		"last_activity_ms":   state.LastActivityMs,
	})

	pipe.SAdd(ctx, RoomPlayersKey(state.RoomID), hostUID)
	pipe.HSet(ctx, RoomScoresKey(state.RoomID), hostUID, 0)
	pipe.HSet(ctx, RoomStreaksKey(state.RoomID), hostUID, 0)

	if ttlSeconds > 0 {
		expiry := time.Duration(ttlSeconds) * time.Second
		pipe.Expire(ctx, roomKey, expiry)
		pipe.Expire(ctx, RoomPlayersKey(state.RoomID), expiry)
		pipe.Expire(ctx, RoomScoresKey(state.RoomID), expiry)
		pipe.Expire(ctx, RoomStreaksKey(state.RoomID), expiry)
		pipe.Expire(ctx, RoomFinishedKey(state.RoomID), expiry)
	}

	_, err := pipe.Exec(ctx)
	return err
}

func (r *RedisRepository) AddPlayer(ctx context.Context, roomID, uid string, ttlSeconds int64) error {
	pipe := r.Rdb.TxPipeline()
	pipe.SAdd(ctx, RoomPlayersKey(roomID), uid)
	pipe.HSetNX(ctx, RoomScoresKey(roomID), uid, 0)
	pipe.HSetNX(ctx, RoomStreaksKey(roomID), uid, 0)
	if ttlSeconds > 0 {
		expiry := time.Duration(ttlSeconds) * time.Second
		pipe.Expire(ctx, RoomPlayersKey(roomID), expiry)
		pipe.Expire(ctx, RoomScoresKey(roomID), expiry)
		pipe.Expire(ctx, RoomStreaksKey(roomID), expiry)
		pipe.Expire(ctx, RoomFinishedKey(roomID), expiry)
	}
	_, err := pipe.Exec(ctx)
	return err
}

func (r *RedisRepository) PlayerCount(ctx context.Context, roomID string) (int64, error) {
	return r.Rdb.SCard(ctx, RoomPlayersKey(roomID)).Result()
}

func (r *RedisRepository) PlayerUIDs(ctx context.Context, roomID string) ([]string, error) {
	return r.Rdb.SMembers(ctx, RoomPlayersKey(roomID)).Result()
}

func (r *RedisRepository) FinishedCount(ctx context.Context, roomID string) (int64, error) {
	return r.Rdb.SCard(ctx, RoomFinishedKey(roomID)).Result()
}

// MarkPlayerFinished adds a player to the finished set (used when a disconnected
// player forfeits). Also marks their player state hash as finished.
func (r *RedisRepository) MarkPlayerFinished(ctx context.Context, roomID, uid string) error {
	pipe := r.Rdb.TxPipeline()
	pipe.SAdd(ctx, RoomFinishedKey(roomID), uid)
	pipe.HSet(ctx, RoomPlayerStateKey(roomID, uid), "finished", "true")
	_, err := pipe.Exec(ctx)
	return err
}

// ---------------------------------------------------------------------------
// Room state
// ---------------------------------------------------------------------------

func (r *RedisRepository) GetRoomState(ctx context.Context, roomID string) (RoomState, error) {
	data, err := r.Rdb.HGetAll(ctx, RoomKey(roomID)).Result()
	if err != nil {
		return RoomState{}, err
	}
	if len(data) == 0 {
		return RoomState{}, redis.Nil
	}

	return RoomState{
		RoomID:           data["room_id"],
		RoomCode:         data["room_code"],
		RoomType:         RoomType(data["room_type"]),
		ModeID:           data["mode_id"],
		HostUID:          data["host_uid"],
		Phase:            RoomPhase(data["phase"]),
		QuestionsPerGame: parseInt(data["questions_per_game"]),
		MaxPlayers:       parseInt(data["max_players"]),
		IsPublic:         data["is_public"] == "true",
		CreatedAtMs:      parseInt64(data["created_at_ms"]),
		LastActivityMs:   parseInt64(data["last_activity_ms"]),
	}, nil
}

func (r *RedisRepository) UpdateRoomState(ctx context.Context, state RoomState, ttlSeconds int64) error {
	pipe := r.Rdb.TxPipeline()
	pipe.HSet(ctx, RoomKey(state.RoomID), map[string]interface{}{
		"room_code":          state.RoomCode,
		"room_type":          string(state.RoomType),
		"mode_id":            state.ModeID,
		"host_uid":           state.HostUID,
		"phase":              string(state.Phase),
		"questions_per_game": state.QuestionsPerGame,
		"max_players":        state.MaxPlayers,
		"is_public":          boolToStr(state.IsPublic),
		"created_at_ms":      state.CreatedAtMs,
		"last_activity_ms":   state.LastActivityMs,
	})
	if ttlSeconds > 0 {
		pipe.Expire(ctx, RoomKey(state.RoomID), time.Duration(ttlSeconds)*time.Second)
	}
	_, err := pipe.Exec(ctx)
	return err
}

func (r *RedisRepository) UpdateRoomActivity(ctx context.Context, roomID string, lastActivityMs int64) error {
	return r.Rdb.HSet(ctx, RoomKey(roomID), "last_activity_ms", lastActivityMs).Err()
}

// ---------------------------------------------------------------------------
// Player state
// ---------------------------------------------------------------------------

func (r *RedisRepository) InitPlayerState(ctx context.Context, roomID, uid string, nowMs int64, ttlSeconds int64) error {
	key := RoomPlayerStateKey(roomID, uid)
	pipe := r.Rdb.TxPipeline()
	pipe.HSet(ctx, key, map[string]interface{}{
		"room_id":          roomID,
		"uid":              uid,
		"question_index":   0,
		"score":            0,
		"streak":           0,
		"finished":         "false",
		"last_activity_ms": nowMs,
	})
	if ttlSeconds > 0 {
		expiry := time.Duration(ttlSeconds) * time.Second
		pipe.Expire(ctx, key, expiry)
	}
	_, err := pipe.Exec(ctx)
	return err
}

func (r *RedisRepository) GetPlayerState(ctx context.Context, roomID, uid string) (PlayerState, error) {
	data, err := r.Rdb.HGetAll(ctx, RoomPlayerStateKey(roomID, uid)).Result()
	if err != nil {
		return PlayerState{}, err
	}
	if len(data) == 0 {
		return PlayerState{}, redis.Nil
	}

	return PlayerState{
		RoomID:         data["room_id"],
		UID:            data["uid"],
		QuestionIndex:  parseInt(data["question_index"]),
		Score:          parseInt64(data["score"]),
		Streak:         parseInt(data["streak"]),
		Finished:       data["finished"] == "true",
		LastActivityMs: parseInt64(data["last_activity_ms"]),
	}, nil
}

// ---------------------------------------------------------------------------
// Questions storage
// ---------------------------------------------------------------------------

func (r *RedisRepository) StoreRoomQuestions(ctx context.Context, roomID string, questionsJSON []string, ttl int) error {
	key := RoomQuestionsKey(roomID)
	pipe := r.Rdb.TxPipeline()

	args := make([]interface{}, len(questionsJSON))
	for i, q := range questionsJSON {
		args[i] = q
	}
	pipe.RPush(ctx, key, args...)

	if ttl > 0 {
		pipe.Expire(ctx, key, time.Duration(ttl)*time.Second)
	}
	_, err := pipe.Exec(ctx)
	return err
}

func (r *RedisRepository) GetQuestionAtIndex(ctx context.Context, roomID string, index int) (string, error) {
	key := RoomQuestionsKey(roomID)
	return r.Rdb.LIndex(ctx, key, int64(index)).Result()
}

// AppendRoomQuestions appends additional questions to an existing room question list.
func (r *RedisRepository) AppendRoomQuestions(ctx context.Context, roomID string, questionsJSON []string, ttl int) error {
	key := RoomQuestionsKey(roomID)
	args := make([]interface{}, len(questionsJSON))
	for i, q := range questionsJSON {
		args[i] = q
	}
	pipe := r.Rdb.TxPipeline()
	pipe.RPush(ctx, key, args...)
	if ttl > 0 {
		pipe.Expire(ctx, key, time.Duration(ttl)*time.Second)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// GetQuestionCount returns how many questions are stored for a room.
func (r *RedisRepository) GetQuestionCount(ctx context.Context, roomID string) (int64, error) {
	return r.Rdb.LLen(ctx, RoomQuestionsKey(roomID)).Result()
}

// ---------------------------------------------------------------------------
// Atomic answer submission via Lua script
// ---------------------------------------------------------------------------

type SubmitAnswerArgs struct {
	RoomID           string
	UID              string
	QuestionIndex    int
	AnswerJSON       string
	ScoreDelta       int64
	NowMs            int64
	NewStreak        int
	NewQuestionIndex int
	Finished         bool
}

type SubmitAnswerResult struct {
	Accepted bool
	Reason   string
}

var submitPlayerAnswerScript = redis.NewScript(`
local roomKey = KEYS[1]
local playerKey = KEYS[2]
local answersKey = KEYS[3]
local answeredKey = KEYS[4]
local scoresKey = KEYS[5]
local leaderboardKey = KEYS[6]
local finishedKey = KEYS[7]
local streaksKey = KEYS[8]

local uid = ARGV[1]
local questionIndex = ARGV[2]
local answerJSON = ARGV[3]
local scoreDelta = tonumber(ARGV[4])
local nowMs = ARGV[5]
local newStreak = ARGV[6]
local newQuestionIndex = ARGV[7]
local finished = ARGV[8]

-- Check player not already finished
local playerFinished = redis.call("HGET", playerKey, "finished")
if playerFinished == "true" then
  return "err:finished"
end

-- Check question index matches what server expects
local currentIndex = redis.call("HGET", playerKey, "question_index")
if currentIndex ~= questionIndex then
  return "err:index_mismatch"
end

-- Prevent duplicate answers for same question
if redis.call("SADD", answeredKey, questionIndex) == 0 then
  return "err:duplicate"
end

-- Store the answer
redis.call("HSET", answersKey, questionIndex, answerJSON)

-- Update scores
redis.call("HINCRBY", scoresKey, uid, scoreDelta)
redis.call("ZINCRBY", leaderboardKey, scoreDelta, uid)

-- Update player state atomically
redis.call("HINCRBY", playerKey, "score", scoreDelta)
redis.call("HSET", playerKey, "streak", newStreak)
redis.call("HSET", playerKey, "question_index", newQuestionIndex)
redis.call("HSET", playerKey, "finished", finished)
redis.call("HSET", playerKey, "last_activity_ms", nowMs)

-- Update streaks hash
redis.call("HSET", streaksKey, uid, newStreak)

-- Update room activity
redis.call("HSET", roomKey, "last_activity_ms", nowMs)

-- Mark player as finished if done
if finished == "true" then
  redis.call("SADD", finishedKey, uid)
end

return "ok"
`)

func (r *RedisRepository) SubmitAnswer(ctx context.Context, args SubmitAnswerArgs) (SubmitAnswerResult, error) {
	keys := []string{
		RoomKey(args.RoomID),
		RoomPlayerStateKey(args.RoomID, args.UID),
		RoomPlayerAnswersKey(args.RoomID, args.UID),
		RoomPlayerAnsweredKey(args.RoomID, args.UID),
		RoomScoresKey(args.RoomID),
		RoomLeaderboardKey(args.RoomID),
		RoomFinishedKey(args.RoomID),
		RoomStreaksKey(args.RoomID),
	}

	finishedStr := "false"
	if args.Finished {
		finishedStr = "true"
	}

	values := []interface{}{
		args.UID,
		strconv.Itoa(args.QuestionIndex),
		args.AnswerJSON,
		args.ScoreDelta,
		args.NowMs,
		strconv.Itoa(args.NewStreak),
		strconv.Itoa(args.NewQuestionIndex),
		finishedStr,
	}

	result, err := submitPlayerAnswerScript.Run(ctx, r.Rdb, keys, values...).Result()
	if err != nil {
		return SubmitAnswerResult{Accepted: false, Reason: err.Error()}, err
	}

	msg, ok := result.(string)
	if !ok {
		return SubmitAnswerResult{Accepted: false, Reason: "unknown lua result"}, nil
	}

	if msg == "ok" {
		return SubmitAnswerResult{Accepted: true}, nil
	}

	return SubmitAnswerResult{Accepted: false, Reason: msg}, nil
}

// ---------------------------------------------------------------------------
// Deadline management
// ---------------------------------------------------------------------------

func (r *RedisRepository) SetRoomDeadline(ctx context.Context, roomID string, deadlineMs int64) error {
	return r.Rdb.ZAdd(ctx, RoomsDeadlinesKey(), &redis.Z{Score: float64(deadlineMs), Member: roomID}).Err()
}

func (r *RedisRepository) ClearRoomDeadline(ctx context.Context, roomID string) error {
	return r.Rdb.ZRem(ctx, RoomsDeadlinesKey(), roomID).Err()
}

func (r *RedisRepository) PopDueRooms(ctx context.Context, limit int64) ([]string, error) {
	if limit <= 0 {
		limit = 50
	}
	nowMs, err := r.NowMs(ctx)
	if err != nil {
		return nil, err
	}

	entries, err := r.Rdb.ZRangeByScore(ctx, RoomsDeadlinesKey(), &redis.ZRangeBy{
		Min:   "-inf",
		Max:   strconv.FormatInt(nowMs, 10),
		Count: limit,
	}).Result()
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, nil
	}

	ifaces := make([]interface{}, len(entries))
	for i, e := range entries {
		ifaces[i] = e
	}
	_ = r.Rdb.ZRem(ctx, RoomsDeadlinesKey(), ifaces...).Err()
	return entries, nil
}

// ---------------------------------------------------------------------------
// Room cleanup
// ---------------------------------------------------------------------------

func (r *RedisRepository) DeleteRoom(ctx context.Context, roomID string) error {
	keys := []string{
		RoomKey(roomID),
		RoomPlayersKey(roomID),
		RoomScoresKey(roomID),
		RoomStreaksKey(roomID),
		RoomLeaderboardKey(roomID),
		RoomFinishedKey(roomID),
		RoomQuestionsKey(roomID),
	}

	// Scan for per-player keys
	pattern := RoomKey(roomID) + ":player:*"
	cursor := uint64(0)
	for {
		var batch []string
		var err error
		batch, cursor, err = r.Rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}
		keys = append(keys, batch...)
		if cursor == 0 {
			break
		}
	}

	if len(keys) == 0 {
		return nil
	}
	return r.Rdb.Del(ctx, keys...).Err()
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func parseInt(value string) int {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func parseInt64(value string) int64 {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0
	}
	return parsed
}

func parseFloat(value string) float64 {
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return parsed
}

func boolToStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
