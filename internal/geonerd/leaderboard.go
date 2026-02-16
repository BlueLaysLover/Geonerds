package geonerd

import (
	"context"
)

// LeaderboardEntry represents a single user in a leaderboard response.
type LeaderboardEntry struct {
	// UID is the user identifier.
	UID string
	// Score is the leaderboard score value.
	Score float64
	// Rank is the 1-based rank position.
	Rank int64
}

// GetLeaderboard returns the top N entries from a leaderboard key.
func (e *Engine) GetLeaderboard(ctx context.Context, key string, limit int64) ([]LeaderboardEntry, error) {
	if limit <= 0 {
		limit = 50
	}

	values, err := e.Rdb.ZRevRangeWithScores(ctx, key, 0, limit-1).Result()
	if err != nil {
		return nil, err
	}

	entries := make([]LeaderboardEntry, 0, len(values))
	for idx, value := range values {
		uid, _ := value.Member.(string)
		entries = append(entries, LeaderboardEntry{
			UID:   uid,
			Score: value.Score,
			Rank:  int64(idx + 1),
		})
	}

	return entries, nil
}

// GetRank returns the 1-based rank for a user in the leaderboard.
func (e *Engine) GetRank(ctx context.Context, key, uid string) (int64, error) {
	rank, err := e.Rdb.ZRevRank(ctx, key, uid).Result()
	if err != nil {
		return 0, err
	}

	return rank + 1, nil
}
