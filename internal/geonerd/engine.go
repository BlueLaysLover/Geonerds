package geonerd

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strconv"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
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
// This is also a legacy function i think?? , now the room manager manages the joining.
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
// func (e *Engine) SetReady(ctx context.Context, roomID, uid string) (bool, error) {
// 	if err := e.Repo.SetReady(ctx, roomID, uid, e.Config.RoomTTLSeconds); err != nil {
// 		return false, err
// 	}

// 	playerCount, readyCount, err := e.Repo.PlayerAndReadyCounts(ctx, roomID)
// 	if err != nil {
// 		return false, err
// 	}

// 	// Start the game only when every player is ready.
// 	if playerCount > 0 && playerCount == readyCount {
// 		if err := e.StartGame(ctx, roomID); err != nil {
// 			return false, err
// 		}
// 		return true, nil
// 	}

// 	return false, nil
// }

// StartGame transitions the room into the first round.
// // Legacyyyyyy
// func (e *Engine) StartGame(ctx context.Context, roomID string) error {
// 	state, err := e.Repo.GetRoomState(ctx, roomID)
// 	if err != nil {
// 		return err
// 	}

// 	if state.Phase != RoomPhaseLobby {
// 		return errors.New("room not in lobby state")
// 	}

// 	state.Phase = RoomPhaseInRound

// 	if err := e.Repo.UpdateRoomState(ctx, state, e.Config.RoomTTLSeconds); err != nil {
// 		return err
// 	}

// 	_, err = e.StartRound(ctx, roomID)
// 	return err
// }

// Questino
func (e *Engine) QuestionJSON(ctx context.Context, roomID string) ([]string, error) {
	state, err := e.Repo.GetRoomState(ctx, roomID)
	if err != nil {
		return nil, err
	}

	if state.Phase != RoomPhaseInRound {
		return nil, errors.New("room not in round phase")
	}

	mode, err := e.Modes.MustGet(state.ModeID)
	if err != nil {
		return nil, err
	}

	var questionTrack []string

	for i := 0; i < state.QuestionsPerGame; i++ {
		question, err := mode.Generate(ctx, 1)
		if err != nil {
			return nil, err
		}

		nowMs, err := e.Repo.NowMs(ctx)
		if err != nil {
			return nil, err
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

		jsonData, err := json.Marshal(round)
		if err != nil {
			log.Println("Error Marshalling question into json data")
			return nil, err
		}

		questionTrack = append(questionTrack, string(jsonData))

	}

	return questionTrack, nil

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

func (e *Engine) GetRoomQuestionAtIndex(ctx context.Context, roomID string, index int) (string, error) {
	key := RoomKey(roomID) + ":questions"

	val, err := e.Rdb.LIndex(ctx, key, int64(index)).Result()
	if err != nil {
		return "", errors.New("Question Index out of bounds shayad")
	}

	return val, nil

}

func (e *Engine) SubmitAnswer(ctx context.Context, Submission AnswerSubmission, client *models.Client) (AnswerRecord, error) {

	state, err := e.Repo.GetRoomState(ctx, Submission.RoomID)
	if err != nil {
		return AnswerRecord{}, err
	}

	if state.Phase != RoomPhaseInRound {
		return AnswerRecord{}, errors.New("Room Not In Round")
	}

	// room is in round , can try to submit answer

	if client.RoomCode == "" {
		return AnswerRecord{}, errors.New("Client not in room")
	}

	playerstatekey := RoomPlayerStateKey(client.RoomCode, client.ID)

	storedIdxStr, err := e.Rdb.HGet(ctx, playerstatekey, "question_index").Result()
	if err != nil {
		log.Println("Error getting actual index user is supposed to answer from redis")
		return AnswerRecord{}, err
	}

	storedIdx, _ := strconv.Atoi(storedIdxStr)

	if storedIdx != Submission.QuestionIndex {
		log.Println("Question index mismatch")

		return AnswerRecord{}, errors.New("Question index mismatch")
	}

	questionJSON, err := e.GetRoomQuestionAtIndex(ctx, client.RoomCode, Submission.QuestionIndex)
	if err != nil {
		log.Println("Error getting question JSON from Redis")
		return AnswerRecord{}, err
	}

	var round RoundRecord

	if err := json.Unmarshal([]byte(questionJSON), &round); err != nil {
		return AnswerRecord{}, err
	}
	scoreDelta := 0
	correct := true
	if Submission.Answer == round.AnswerKey {
		// Correct answer
		// noww ?

	} else {
		correct = false
	}

	// Answer record json  -> AnswerJSON
	answerrecord := AnswerRecord{
		UID:        client.ID,
		Answer:     Submission.Answer,
		Correct:    correct,
		ScoreDelta: int64(scoreDelta),
	}

	jsondata, err := json.Marshal(answerrecord)
	if err != nil {
		log.Println("Error marshalling answer record to JSON")
		return AnswerRecord{}, err
	}

	submitanswer := SubmitAnswerArgs{
		RoomID:        client.RoomCode,
		UID:           client.ID,
		QuestionIndex: Submission.QuestionIndex,
		AnswerJSON:    string(jsondata),
	}

	submitanswerresult, err := e.Repo.SubmitAnswer(ctx, submitanswer)

	if err != nil {
		log.Println("Error submitting answer")
		return AnswerRecord{}, err
	}

	if submitanswerresult.Accepted {
		log.Println("Answer submitted successfully for the client", client.ID, "for index", submitanswer.QuestionIndex)
	} else {
		log.Println("Answer submission failed for the client", client.ID, "for index", submitanswer.QuestionIndex)
	}

	return answerrecord, nil
}
