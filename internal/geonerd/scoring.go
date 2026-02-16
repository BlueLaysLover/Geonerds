package geonerd

import "math"

// ScoreConfig defines the scoring parameters that apply across modes.
type ScoreConfig struct {
	// BasePoints is the baseline score for a correct answer.
	BasePoints int64
	// WrongPenalty is the penalty applied for incorrect answers.
	WrongPenalty int64
	// StreakBonusPer is the bonus added per streak level.
	StreakBonusPer int64
	// MaxStreakBonus caps the streak bonus to prevent farming.
	MaxStreakBonus int64
}

// DefaultScoreConfig returns balanced defaults that discourage brute-force.
func DefaultScoreConfig() ScoreConfig {
	return ScoreConfig{
		BasePoints:      100,
		WrongPenalty:    30,
		StreakBonusPer:  5,
		MaxStreakBonus:  25,
	}
}

// ScoreInput collects all inputs required to compute a score.
type ScoreInput struct {
	// Correct is true if the answer matched the server truth.
	Correct bool
	// ResponseTimeMs is the server-calculated response time.
	ResponseTimeMs int64
	// TimeLimitMs is the max allowed time for the round.
	TimeLimitMs int64
	// Difficulty is the question difficulty factor (0.5 to 2.0).
	Difficulty float64
	// Streak is the player's current streak count.
	Streak int
	// ModeWeight is a per-mode scaling factor.
	ModeWeight float64
}

// ScoreBreakdown details the scoring components for auditing and telemetry.
type ScoreBreakdown struct {
	// Base is the base score before time and streak bonuses.
	Base int64
	// TimeFactor is the normalized 0..1 factor for response time.
	TimeFactor float64
	// TimeBonus is the bonus from answering quickly.
	TimeBonus int64
	// StreakBonus is the bonus from consecutive correct answers.
	StreakBonus int64
	// Penalty is the penalty applied for incorrect answers.
	Penalty int64
	// Total is the final score delta.
	Total int64
}

// ComputeScore applies the GeoNerd scoring formula.
//
// Formula:
// - time_factor = max(0, 1 - (t / T))
// - correct_score = base * difficulty * (0.5 + 0.5 * time_factor)
// - streak_bonus = min(max_streak_bonus, streak * streak_bonus_per)
// - total = correct_score + streak_bonus - wrong_penalty (if incorrect)
func ComputeScore(input ScoreInput, cfg ScoreConfig) ScoreBreakdown {
	// Guard against divide-by-zero and negative limits.
	safeLimit := float64(input.TimeLimitMs)
	if safeLimit <= 0 {
		safeLimit = 1
	}

	// Normalize response time into a 0..1 factor.
	timeFactor := 1.0 - (float64(input.ResponseTimeMs) / safeLimit)
	timeFactor = math.Max(0, timeFactor)

	// Compute the base score for a correct answer.
	base := float64(cfg.BasePoints) * input.Difficulty * input.ModeWeight
	correctScore := base * (0.5 + 0.5*timeFactor)
	baseHalf := base * 0.5

	// Compute streak bonus with a cap to prevent farming.
	streakBonus := int64(input.Streak) * cfg.StreakBonusPer
	if streakBonus > cfg.MaxStreakBonus {
		streakBonus = cfg.MaxStreakBonus
	}

	// Apply penalty if incorrect.
	penalty := int64(0)
	if !input.Correct {
		penalty = cfg.WrongPenalty
		correctScore = 0
		streakBonus = 0
	}

	total := int64(math.Round(correctScore)) + streakBonus - penalty
	timeBonus := int64(math.Round(math.Max(0, correctScore-baseHalf)))

	return ScoreBreakdown{
		Base:        int64(math.Round(base)),
		TimeFactor:  timeFactor,
		TimeBonus:   timeBonus,
		StreakBonus: streakBonus,
		Penalty:     penalty,
		Total:       total,
	}
}
