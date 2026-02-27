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
	// Rdb is the Redis client used for all calls.
	Rdb *redis.Client
}

// NewRedisRepository creates a repository wrapper for Redis.
func NewRedisRepository(rdb *redis.Client) *RedisRepository {
	return &RedisRepository{Rdb: rdb}
}

// NowMs returns the Redis server time in milliseconds.
//
// This ensures all servers compute time consistently.
func (r *RedisRepository) NowMs(ctx context.Context) (int64, error) {
	serverTime, err := r.Rdb.Time(ctx).Result()
	if err != nil {
		return 0, err
	}
	return serverTime.UnixMilli(), nil
}

// CreateRoom stores the room metadata and initializes sets.
func (r *RedisRepository) CreateRoom(ctx context.Context, state RoomState, hostUID string, ttlSeconds int64) error {
	if state.RoomID == "" {
		return errors.New("room id required")
	}

	roomKey := RoomKey(state.RoomID)
	pipe := r.Rdb.TxPipeline()

	pipe.HSet(ctx, roomKey, map[string]interface{}{
		"room_id":            state.RoomID,
		"mode_id":            state.ModeID,
		"host_uid":           state.HostUID,
		"phase":              string(state.Phase),
		"questions_per_game": state.QuestionsPerGame,
		"max_players":        state.MaxPlayers,
		"created_at_ms":      state.CreatedAtMs,
		"last_activity_ms":   state.LastActivityMs,
	})

	// Initialize players and scores with the host.
	pipe.SAdd(ctx, RoomPlayersKey(state.RoomID), hostUID)
	pipe.HSet(ctx, RoomScoresKey(state.RoomID), hostUID, 0)
	pipe.HSet(ctx, RoomStreaksKey(state.RoomID), hostUID, 0)
	pipe.SRem(ctx, RoomFinishedKey(state.RoomID), hostUID)

	if ttlSeconds > 0 {
		expiry := time.Duration(ttlSeconds) * time.Second
		pipe.Expire(ctx, roomKey, expiry)
		pipe.Expire(ctx, RoomPlayersKey(state.RoomID), expiry)
		pipe.Expire(ctx, RoomScoresKey(state.RoomID), expiry)
		pipe.Expire(ctx, RoomStreaksKey(state.RoomID), expiry)
		pipe.Expire(ctx, RoomReadyKey(state.RoomID), expiry)
		pipe.Expire(ctx, RoomLeaderboardKey(state.RoomID), expiry)
		pipe.Expire(ctx, RoomFinishedKey(state.RoomID), expiry)
	}

	_, err := pipe.Exec(ctx)
	return err
}

// AddPlayer adds a user to the room player set and initializes their score.
func (r *RedisRepository) AddPlayer(ctx context.Context, roomID, uid string, ttlSeconds int64) error {
	pipe := r.Rdb.TxPipeline()
	pipe.SAdd(ctx, RoomPlayersKey(roomID), uid)
	pipe.HSetNX(ctx, RoomScoresKey(roomID), uid, 0) // without overwriting existing score, reconnecting keeps the score
	pipe.HSetNX(ctx, RoomStreaksKey(roomID), uid, 0)
	pipe.SRem(ctx, RoomFinishedKey(roomID), uid)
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

// SetReady marks a player as ready for the room.
func (r *RedisRepository) SetReady(ctx context.Context, roomID, uid string, ttlSeconds int64) error {
	pipe := r.Rdb.TxPipeline()
	pipe.SAdd(ctx, RoomReadyKey(roomID), uid)
	if ttlSeconds > 0 {
		pipe.Expire(ctx, RoomReadyKey(roomID), time.Duration(ttlSeconds)*time.Second)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// PlayerCount returns the number of players in a room.
func (r *RedisRepository) PlayerCount(ctx context.Context, roomID string) (int64, error) {
	return r.Rdb.SCard(ctx, RoomPlayersKey(roomID)).Result()
}

// PlayerAndReadyCounts returns both player and ready counts.
func (r *RedisRepository) PlayerAndReadyCounts(ctx context.Context, roomID string) (int64, int64, error) {
	pipe := r.Rdb.Pipeline()
	players := pipe.SCard(ctx, RoomPlayersKey(roomID))
	ready := pipe.SCard(ctx, RoomReadyKey(roomID))
	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, 0, err
	}

	return players.Val(), ready.Val(), nil
}

// PlayerUIDs returns the list of player UIDs for the room.
func (r *RedisRepository) PlayerUIDs(ctx context.Context, roomID string) ([]string, error) {
	return r.Rdb.SMembers(ctx, RoomPlayersKey(roomID)).Result()
}

// FinishedCount returns the number of finished players for the room.
func (r *RedisRepository) FinishedCount(ctx context.Context, roomID string) (int64, error) {
	return r.Rdb.SCard(ctx, RoomFinishedKey(roomID)).Result()
}

// GetRoomState reads the room hash and converts it into a RoomState struct.
func (r *RedisRepository) GetRoomState(ctx context.Context, roomID string) (RoomState, error) {
	data, err := r.Rdb.HGetAll(ctx, RoomKey(roomID)).Result()
	if err != nil {
		return RoomState{}, err
	}
	if len(data) == 0 {
		return RoomState{}, redis.Nil
	}

	state := RoomState{
		RoomID:           data["room_id"],
		ModeID:           data["mode_id"],
		HostUID:          data["host_uid"],
		Phase:            RoomPhase(data["phase"]),
		QuestionsPerGame: parseInt(data["questions_per_game"]),
		MaxPlayers:       parseInt(data["max_players"]),
		CreatedAtMs:      parseInt64(data["created_at_ms"]),
		LastActivityMs:   parseInt64(data["last_activity_ms"]),
	}

	return state, nil
}

// UpdateRoomState writes the room hash with the latest state.
func (r *RedisRepository) UpdateRoomState(ctx context.Context, state RoomState, ttlSeconds int64) error {
	pipe := r.Rdb.TxPipeline()
	pipe.HSet(ctx, RoomKey(state.RoomID), map[string]interface{}{
		"mode_id":            state.ModeID,
		"host_uid":           state.HostUID,
		"phase":              string(state.Phase),
		"questions_per_game": state.QuestionsPerGame,
		"max_players":        state.MaxPlayers,
		"created_at_ms":      state.CreatedAtMs,
		"last_activity_ms":   state.LastActivityMs,
	})
	if ttlSeconds > 0 {
		pipe.Expire(ctx, RoomKey(state.RoomID), time.Duration(ttlSeconds)*time.Second)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// UpdateRoomActivity updates only the last activity timestamp.
func (r *RedisRepository) UpdateRoomActivity(ctx context.Context, roomID string, lastActivityMs int64) error {
	return r.Rdb.HSet(ctx, RoomKey(roomID), "last_activity_ms", lastActivityMs).Err()
}

// InitPlayerState initializes a player's per-room state.
func (r *RedisRepository) InitPlayerState(ctx context.Context, roomID, uid string, nowMs int64, ttlSeconds int64) error {
	pipe := r.Rdb.TxPipeline()
	pipe.HSet(ctx, RoomPlayerStateKey(roomID, uid), map[string]interface{}{
		"room_id":          roomID,
		"uid":              uid,
		"question_index":   0,
		"score":            0,
		"streak":           0,
		"finished":         false,
		"last_activity_ms": nowMs,
	})
	if ttlSeconds > 0 {
		expiry := time.Duration(ttlSeconds) * time.Second
		pipe.Expire(ctx, RoomPlayerStateKey(roomID, uid), expiry)
		pipe.Expire(ctx, RoomPlayerQuestionKey(roomID, uid), expiry)
		pipe.Expire(ctx, RoomPlayerAnswersKey(roomID, uid), expiry)
		pipe.Expire(ctx, RoomPlayerAnsweredKey(roomID, uid), expiry)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// GetPlayerState reads the per-player state hash.
func (r *RedisRepository) GetPlayerState(ctx context.Context, roomID, uid string) (PlayerState, error) {
	data, err := r.Rdb.HGetAll(ctx, RoomPlayerStateKey(roomID, uid)).Result()
	if err != nil {
		return PlayerState{}, err
	}
	if len(data) == 0 {
		return PlayerState{}, redis.Nil
	}

	questionIndex := parseInt(data["question_index"])
	// i dont think i need this migration , but just in case ...
	if data["question_index"] == "" && data["round_index"] != "" {
		questionIndex = parseInt(data["round_index"])
		// Best-effort migration from the legacy round_index field.
		_ = r.Rdb.HSet(ctx, RoomPlayerStateKey(roomID, uid), "question_index", questionIndex).Err()
	}

	state := PlayerState{
		RoomID:         data["room_id"],
		UID:            data["uid"],
		QuestionIndex:  questionIndex,
		Score:          parseInt64(data["score"]),
		Streak:         parseInt(data["streak"]),
		Finished:       data["finished"] == "true",
		LastActivityMs: parseInt64(data["last_activity_ms"]),
	}

	return state, nil
}

// game engine storing question
// StorePlayerQuestion stores the active question for a player.
func (r *RedisRepository) StorePlayerQuestion(ctx context.Context, question PlayerQuestion, ttlSeconds int64) error {
	pipe := r.Rdb.TxPipeline()
	pipe.HSet(ctx, RoomPlayerQuestionKey(question.RoomID, question.UID), map[string]interface{}{
		"room_id":        question.RoomID,
		"uid":            question.UID,
		"question_index": question.QuestionIndex,
		"question_id":    question.QuestionID,
		"mode_id":        question.ModeID,
		"payload_json":   question.PayloadJSON,
		"answer_key":     question.AnswerKey,
		"difficulty":     question.Difficulty,
		"time_limit_ms":  question.TimeLimitMs,
		"deadline_ms":    question.DeadlineMs,
		"created_at_ms":  question.CreatedAtMs,
	})
	if ttlSeconds > 0 {
		expiry := time.Duration(ttlSeconds) * time.Second
		pipe.Expire(ctx, RoomPlayerQuestionKey(question.RoomID, question.UID), expiry)
		pipe.Expire(ctx, RoomPlayerAnswersKey(question.RoomID, question.UID), expiry)
		pipe.Expire(ctx, RoomPlayerAnsweredKey(question.RoomID, question.UID), expiry)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// client retrieving the question
// GetPlayerQuestion loads the active question for a player.
func (r *RedisRepository) GetPlayerQuestion(ctx context.Context, roomID, uid string) (PlayerQuestion, error) {
	data, err := r.Rdb.HGetAll(ctx, RoomPlayerQuestionKey(roomID, uid)).Result()
	if err != nil {
		return PlayerQuestion{}, err
	}
	if len(data) == 0 {
		return PlayerQuestion{}, redis.Nil
	}

	questionIndex := parseInt(data["question_index"])
	if data["question_index"] == "" && data["round_index"] != "" {
		questionIndex = parseInt(data["round_index"])
		// Best-effort migration from the legacy round_index field.
		_ = r.Rdb.HSet(ctx, RoomPlayerQuestionKey(roomID, uid), "question_index", questionIndex).Err()
	}

	question := PlayerQuestion{
		RoomID:        data["room_id"],
		UID:           data["uid"],
		QuestionIndex: questionIndex,
		QuestionID:    data["question_id"],
		ModeID:        data["mode_id"],
		PayloadJSON:   data["payload_json"],
		AnswerKey:     data["answer_key"],
		Difficulty:    parseFloat(data["difficulty"]),
		TimeLimitMs:   parseInt64(data["time_limit_ms"]),
		DeadlineMs:    parseInt64(data["deadline_ms"]),
		CreatedAtMs:   parseInt64(data["created_at_ms"]),
	}

	return question, nil
}

// ClearPlayerQuestion removes the active question entry for a player.
func (r *RedisRepository) ClearPlayerQuestion(ctx context.Context, roomID, uid string) error {
	return r.Rdb.Del(ctx, RoomPlayerQuestionKey(roomID, uid)).Err()
}

// StoreRound persists the round record to Redis.
func (r *RedisRepository) StoreRound(ctx context.Context, round RoundRecord, ttlSeconds int64) error {
	pipe := r.Rdb.TxPipeline()
	pipe.HSet(ctx, RoomRoundKey(round.RoomID), map[string]interface{}{
		"room_id":       round.RoomID,
		"question_id":   round.QuestionID,
		"mode_id":       round.ModeID,
		"payload_json":  round.PayloadJSON,
		"answer_key":    round.AnswerKey,
		"difficulty":    round.Difficulty,
		"time_limit_ms": round.TimeLimitMs,
		"deadline_ms":   round.DeadlineMs,
		"created_at_ms": round.CreatedAtMs,
	})

	if ttlSeconds > 0 {
		expiry := time.Duration(ttlSeconds) * time.Second
		pipe.Expire(ctx, RoomRoundKey(round.RoomID), expiry)
		pipe.Expire(ctx, RoomRoundAnswersKey(round.RoomID), expiry)
		pipe.Expire(ctx, RoomRoundAnsweredKey(round.RoomID), expiry)
	}

	_, err := pipe.Exec(ctx)
	return err
}

// GetRound retrieves a round record from Redis.
func (r *RedisRepository) GetRound(ctx context.Context, roomID string) (RoundRecord, error) {
	data, err := r.Rdb.HGetAll(ctx, RoomRoundKey(roomID)).Result()
	if err != nil {
		return RoundRecord{}, err
	}
	if len(data) == 0 {
		return RoundRecord{}, redis.Nil
	}

	round := RoundRecord{
		RoomID:      data["room_id"],
		QuestionID:  data["question_id"],
		ModeID:      data["mode_id"],
		PayloadJSON: data["payload_json"],
		AnswerKey:   data["answer_key"],
		Difficulty:  parseFloat(data["difficulty"]),
		TimeLimitMs: parseInt64(data["time_limit_ms"]),
		DeadlineMs:  parseInt64(data["deadline_ms"]),
		CreatedAtMs: parseInt64(data["created_at_ms"]),
	}

	return round, nil
}

// SetRoomDeadline registers a room deadline in the global ZSET.
func (r *RedisRepository) SetRoomDeadline(ctx context.Context, roomID string, deadlineMs int64) error {
	return r.Rdb.ZAdd(ctx, RoomsDeadlinesKey(), &redis.Z{Score: float64(deadlineMs), Member: roomID}).Err()
}

// ClearRoomDeadline removes a room from the deadline ZSET.
func (r *RedisRepository) ClearRoomDeadline(ctx context.Context, roomID string) error {
	return r.Rdb.ZRem(ctx, RoomsDeadlinesKey(), roomID).Err()
}

// PopDueRooms pops up to limit rooms whose deadlines are in the past.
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

	if err := r.Rdb.ZRem(ctx, RoomsDeadlinesKey(), entries).Err(); err != nil {
		return nil, err
	}

	return entries, nil
}

// DeleteRoom removes all keys associated with a room.
func (r *RedisRepository) DeleteRoom(ctx context.Context, roomID string) error {
	keys := []string{
		RoomKey(roomID),
		RoomPlayersKey(roomID),
		RoomReadyKey(roomID),
		RoomScoresKey(roomID),
		RoomStreaksKey(roomID),
		RoomLeaderboardKey(roomID),
		RoomUsedQuestionsKey(roomID),
		RoomFinishedKey(roomID),
	}

	// Scan for round keys and answers.
	cursor := uint64(0)
	pattern := RoomKey(roomID) + ":round:*"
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

	// Scan for per-player state, questions, and answers.
	playerCursor := uint64(0)
	playerPattern := RoomKey(roomID) + ":player:*"
	for {
		var batch []string
		var err error
		batch, playerCursor, err = r.Rdb.Scan(ctx, playerCursor, playerPattern, 100).Result()
		if err != nil {
			return err
		}
		keys = append(keys, batch...)
		if playerCursor == 0 {
			break
		}
	}

	if len(keys) == 0 {
		return nil
	}
	return r.Rdb.Del(ctx, keys...).Err()
}

// GetStreak fetches the player's current streak for a room.
func (r *RedisRepository) GetStreak(ctx context.Context, roomID, uid string) int {
	value, err := r.Rdb.HGet(ctx, RoomStreaksKey(roomID), uid).Result()
	if err != nil {
		return 0
	}

	streak, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}

	return streak
}

// SetStreak updates the player's streak value.
func (r *RedisRepository) SetStreak(ctx context.Context, roomID, uid string, streak int, ttlSeconds int64) error {
	pipe := r.Rdb.TxPipeline()
	pipe.HSet(ctx, RoomStreaksKey(roomID), uid, streak)
	if ttlSeconds > 0 {
		pipe.Expire(ctx, RoomStreaksKey(roomID), time.Duration(ttlSeconds)*time.Second)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// SubmitAnswerArgs packages the Lua script inputs for an answer submission.
type SubmitAnswerArgs struct {
	// RoomID is the room identifier.
	RoomID string
	// UID is the player submitting the answer.
	UID string
	// QuestionIndex is the player's current question index.
	QuestionIndex int
	// AnswerJSON is the serialized AnswerRecord payload.
	AnswerJSON string
	// ScoreDelta is the points to add or subtract.
	ScoreDelta int64
	// NowMs is the server timestamp used for bookkeeping.
	NowMs int64
	// NewStreak is the updated streak after this answer.
	NewStreak int
	// NewQuestionIndex is the next question index for the player.
	NewQuestionIndex int
	// Finished indicates whether the player has completed all rounds.
	Finished bool
}

// SubmitAnswerResult reports whether the answer was accepted.
type SubmitAnswerResult struct {
	// Accepted indicates whether the answer was stored.
	Accepted bool
	// Reason provides a hint if the answer was rejected.
	Reason string
}

var submitPlayerAnswerScript = redis.NewScript(`
local roomKey = KEYS[1]
local playerKey = KEYS[2]
local questionKey = KEYS[3]
local answersKey = KEYS[4]
local answeredKey = KEYS[5]
local scoresKey = KEYS[6]
local leaderboardKey = KEYS[7]
local finishedKey = KEYS[8]

local uid = ARGV[1]
local questionIndex = ARGV[2]
local answerJSON = ARGV[3]
local scoreDelta = tonumber(ARGV[4]) 
local nowMs = ARGV[5]
local newStreak = ARGV[6]
local newQuestionIndex = ARGV[7]
local finished = ARGV[8]

local playerFinished = redis.call(\"HGET\", playerKey, \"finished\")
local currentQuestion = redis.call(\"HGET\", playerKey, \"question_index\")
if not currentQuestion then
  currentQuestion = redis.call(\"HGET\", playerKey, \"round_index\")
end

if playerFinished == \"true\" then
  return {err=\"finished\"}
end
if currentQuestion ~= questionIndex then
  return {err=\"question_mismatch\"}
end
if redis.call(\"SADD\", answeredKey, questionIndex) == 0 then
  return {err=\"duplicate\"}
end

redis.call(\"HSET\", answersKey, questionIndex, answerJSON)
redis.call(\"HINCRBY\", scoresKey, uid, scoreDelta)
redis.call(\"ZINCRBY\", leaderboardKey, scoreDelta, uid)
redis.call(\"HINCRBY\", playerKey, \"score\", scoreDelta)
redis.call(\"HSET\", playerKey, \"streak\", newStreak)
redis.call(\"HSET\", playerKey, \"question_index\", newQuestionIndex)
redis.call(\"HDEL\", playerKey, \"round_index\")
redis.call(\"HSET\", playerKey, \"finished\", finished)
redis.call(\"HSET\", playerKey, \"last_activity_ms\", nowMs)
redis.call(\"HSET\", roomKey, \"last_activity_ms\", nowMs)
redis.call(\"DEL\", questionKey)

if finished == \"true\" then
  redis.call(\"SADD\", finishedKey, uid)
end

return {\"ok\"}
`)

// SubmitAnswer executes the Lua script to store a player's answer atomically.
func (r *RedisRepository) SubmitAnswer(ctx context.Context, args SubmitAnswerArgs) (SubmitAnswerResult, error) {
	keys := []string{
		RoomKey(args.RoomID),
		RoomPlayerStateKey(args.RoomID, args.UID),
		RoomPlayerQuestionKey(args.RoomID, args.UID),
		RoomPlayerAnswersKey(args.RoomID, args.UID),
		RoomPlayerAnsweredKey(args.RoomID, args.UID),
		RoomScoresKey(args.RoomID),
		RoomLeaderboardKey(args.RoomID),
		RoomFinishedKey(args.RoomID),
	}

	finishedValue := "false"
	if args.Finished {
		finishedValue = "true"
	}

	values := []interface{}{
		args.UID,
		strconv.Itoa(args.QuestionIndex),
		args.AnswerJSON,
		args.ScoreDelta,
		args.NowMs,
		strconv.Itoa(args.NewStreak),
		strconv.Itoa(args.NewQuestionIndex),
		finishedValue,
	}

	result, err := submitPlayerAnswerScript.Run(ctx, r.Rdb, keys, values...).Result()
	if err != nil {
		return SubmitAnswerResult{Accepted: false, Reason: err.Error()}, nil
	}

	// Lua returns a single string on success.
	if msg, ok := result.(string); ok && msg == "ok" {
		return SubmitAnswerResult{Accepted: true}, nil
	}

	return SubmitAnswerResult{Accepted: false, Reason: "unknown"}, nil
}

// UpdateLeaderboards increments the global, daily, and room leaderboards.
func (r *RedisRepository) UpdateLeaderboards(ctx context.Context, uid string, delta int64, roomID string, dailyTTLSeconds int64) error {
	if delta == 0 {
		return nil
	}

	dateKey := time.Now().UTC().Format("2006-01-02")
	pipe := r.Rdb.TxPipeline()
	pipe.ZIncrBy(ctx, LeaderboardGlobalKey(), float64(delta), uid)
	pipe.ZIncrBy(ctx, LeaderboardDailyKey(dateKey), float64(delta), uid)
	pipe.ZIncrBy(ctx, LeaderboardRoomKey(roomID), float64(delta), uid)

	if dailyTTLSeconds > 0 {
		pipe.Expire(ctx, LeaderboardDailyKey(dateKey), time.Duration(dailyTTLSeconds)*time.Second)
	}

	_, err := pipe.Exec(ctx)
	return err
}

// parseInt safely converts a string to int, returning 0 on failure.
func parseInt(value string) int {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

// parseInt64 safely converts a string to int64, returning 0 on failure.
func parseInt64(value string) int64 {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0
	}
	return parsed
}

// parseFloat safely converts a string to float64, returning 0 on failure.
func parseFloat(value string) float64 {
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return parsed
}

// QuestionPayload into JSON , and used to store all the preloaded question in the Redis
func (r *RedisRepository) StoreRoomQuestions(ctx context.Context, roomID string, questionsJSON []string, ttl int) error {

	key := RoomKey(roomID) + ":questions"

	return r.Rdb.RPush(ctx, key, questionsJSON).Err()

}

// Fetches question at a particular index ,  need to be used smartly by the room-manager tho.
func (r *RedisRepository) GetQuestionAtIndex(ctx context.Context, roomID string, index int) (string, error) {
	key := RoomKey(roomID) + ":questions"
	return r.Rdb.LIndex(ctx, key, int64(index)).Result()
}
