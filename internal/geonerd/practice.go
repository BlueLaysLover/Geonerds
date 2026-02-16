package geonerd

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// StartPracticeQuestion generates and stores a new practice question.
func (e *Engine) StartPracticeQuestion(ctx context.Context, uid string, opts PracticeOptions) (Question, error) {
	if uid == "" {
		return Question{}, errors.New("uid required")
	}

	mode, err := e.Modes.MustGet(opts.ModeID)
	if err != nil {
		return Question{}, err
	}

	difficulty := 1.0
	question, err := mode.Generate(ctx, difficulty)
	if err != nil {
		return Question{}, err
	}

	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return Question{}, err
	}

	deadlineMs := int64(0)
	if opts.TimerEnabled {
		limit := opts.TimeLimitMs
		if limit <= 0 {
			limit = question.TimeLimitMs
		}
		deadlineMs = nowMs + limit
		question.TimeLimitMs = limit
	}

	// Load existing practice state to preserve score and streak across questions.
	existingState, _ := e.Rdb.HGetAll(ctx, PracticeStateKey(uid)).Result()
	score := parseInt64(existingState["score"])
	streak := parseInt(existingState["streak"])
	lastAnswered := parseInt64(existingState["last_answered_at_ms"])
	if existingState["mode_id"] != "" && existingState["mode_id"] != question.ModeID {
		score = 0
		streak = 0
		lastAnswered = 0
	}

	// Persist practice state and question payload.
	questionRecord := map[string]interface{}{
		"question_id":  question.ID,
		"mode_id":      question.ModeID,
		"payload_json": string(question.Payload),
		"answer_key":   question.AnswerKey,
		"difficulty":   question.Difficulty,
		"time_limit_ms": question.TimeLimitMs,
		"created_at_ms": nowMs,
		"deadline_ms":  deadlineMs,
	}

	stateRecord := map[string]interface{}{
		"uid":                uid,
		"mode_id":            question.ModeID,
		"score":              score,
		"streak":             streak,
		"last_question_id":   question.ID,
		"last_answered_at_ms": lastAnswered,
		"timer_enabled":      opts.TimerEnabled,
		"time_limit_ms":      question.TimeLimitMs,
	}

	pipe := e.Rdb.TxPipeline()
	pipe.HSet(ctx, PracticeQuestionKey(uid), questionRecord)
	pipe.HSet(ctx, PracticeStateKey(uid), stateRecord)
	if e.Config.PracticeTTLSeconds > 0 {
		expiry := time.Duration(e.Config.PracticeTTLSeconds) * time.Second
		pipe.Expire(ctx, PracticeQuestionKey(uid), expiry)
		pipe.Expire(ctx, PracticeStateKey(uid), expiry)
	}
	_, err = pipe.Exec(ctx)

	return question, err
}

// SubmitPracticeAnswer validates and scores a practice answer.
func (e *Engine) SubmitPracticeAnswer(ctx context.Context, uid, answer string) (AnswerRecord, error) {
	if uid == "" {
		return AnswerRecord{}, errors.New("uid required")
	}

	questionData, err := e.Rdb.HGetAll(ctx, PracticeQuestionKey(uid)).Result()
	if err != nil {
		return AnswerRecord{}, err
	}
	if len(questionData) == 0 {
		return AnswerRecord{}, errors.New("no active practice question")
	}

	modeID := questionData["mode_id"]
	mode, err := e.Modes.MustGet(modeID)
	if err != nil {
		return AnswerRecord{}, err
	}

	question := Question{
		ID:          questionData["question_id"],
		ModeID:      modeID,
		Payload:     json.RawMessage(questionData["payload_json"]),
		AnswerKey:   questionData["answer_key"],
		Difficulty:  parseFloat(questionData["difficulty"]),
		TimeLimitMs: parseInt64(questionData["time_limit_ms"]),
	}

	nowMs, err := e.Repo.NowMs(ctx)
	if err != nil {
		return AnswerRecord{}, err
	}

	correct, normalized := mode.Validate(question, answer)

	// Enforce practice timers when a deadline is present.
	deadlineMs := parseInt64(questionData["deadline_ms"])
	if deadlineMs > 0 && nowMs > deadlineMs {
		correct = false
	}

	responseTime := nowMs - parseInt64(questionData["created_at_ms"])
	if responseTime < 0 {
		responseTime = 0
	}

	// Load streak and score from practice state.
	stateData, err := e.Rdb.HGetAll(ctx, PracticeStateKey(uid)).Result()
	if err != nil {
		return AnswerRecord{}, err
	}
	streak := parseInt(stateData["streak"])
	score := parseInt64(stateData["score"])

	scoreBreakdown := ComputeScore(ScoreInput{
		Correct:        correct,
		ResponseTimeMs: responseTime,
		TimeLimitMs:    question.TimeLimitMs,
		Difficulty:     question.Difficulty,
		Streak:         streak,
		ModeWeight:     mode.ScoreWeight(question.Difficulty),
	}, e.ScoreConfig)

	answerRecord := AnswerRecord{
		UID:            uid,
		Answer:         normalized,
		Correct:        correct,
		ResponseTimeMs: responseTime,
		ScoreDelta:     scoreBreakdown.Total,
		AnsweredAtMs:   nowMs,
	}

	// Update streak and score.
	newStreak := 0
	if correct {
		newStreak = streak + 1
	}
	newScore := score + answerRecord.ScoreDelta

	pipe := e.Rdb.TxPipeline()
	pipe.HSet(ctx, PracticeStateKey(uid), map[string]interface{}{
		"score":               newScore,
		"streak":              newStreak,
		"last_answered_at_ms": nowMs,
		"last_question_id":    question.ID,
	})

	// Update practice leaderboard.
	pipe.ZIncrBy(ctx, LeaderboardPracticeKey(), float64(answerRecord.ScoreDelta), uid)
	if e.Config.PracticeTTLSeconds > 0 {
		expiry := time.Duration(e.Config.PracticeTTLSeconds) * time.Second
		pipe.Expire(ctx, PracticeStateKey(uid), expiry)
		pipe.Expire(ctx, PracticeQuestionKey(uid), expiry)
	}

	_, err = pipe.Exec(ctx)
	return answerRecord, err
}
