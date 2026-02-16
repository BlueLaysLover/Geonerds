package geonerd

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// RateLimiter provides a simple Redis-backed fixed-window limiter.
type RateLimiter struct {
	// Rdb is the Redis client used for counters.
	Rdb *redis.Client
}

// NewRateLimiter builds a limiter instance bound to Redis.
func NewRateLimiter(rdb *redis.Client) *RateLimiter {
	return &RateLimiter{Rdb: rdb}
}

// Allow checks whether the action is allowed in the current window.
//
// The window uses a fixed size (windowSeconds), which is sufficient for
// WebSocket answer submission rate limiting.
func (r *RateLimiter) Allow(ctx context.Context, uid, action string, limit int64, windowSeconds int64) (bool, int64, error) {
	if limit <= 0 {
		return true, 0, nil
	}
	if windowSeconds <= 0 {
		windowSeconds = 1
	}

	key := fmt.Sprintf("geonerd:ratelimit:%s:%s", action, uid)
	pipe := r.Rdb.TxPipeline()
	count := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, time.Duration(windowSeconds)*time.Second)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return false, 0, err
	}

	remaining := limit - count.Val()
	return count.Val() <= limit, remaining, nil
}
