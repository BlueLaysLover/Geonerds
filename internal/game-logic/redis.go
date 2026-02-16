// Deprecated: legacy single-mode Redis logic. The new GeoNerd engine lives in
// internal/geonerd and provides mode-agnostic rooms, scoring, and leaderboards.
package gamelogic

import (
	"context"
	"time"

	"strconv"

	"github.com/sharmaurvik/Flags-Guesser.git/data"

	"github.com/go-redis/redis/v8"
)

func initPlayer(ctx context.Context, uid, roomID string) error {
	now := time.Now().UnixMilli()

	return data.Rdb.HSet(ctx, "player:"+uid, map[string]interface{}{
		"room_id":        roomID,
		"q_index":        0,
		"score":          0,
		"start_ts":       now,
		"last_answer_ts": now,
		"finished":       false,
	}).Err()
}

func handleAnswer(ctx context.Context, uid string, correct bool) error {
	key := "player:" + uid

	//  prevent double answers (spam / race)
	ok, _ := data.Rdb.HSetNX(ctx, key, "lock", 1).Result()
	if !ok {
		return nil // already answered this tick
	}
	defer data.Rdb.HDel(ctx, key, "lock")

	//  get player state

	player_data, err := data.Rdb.HGetAll(ctx, key).Result()
	if err != nil || player_data["finished"] == "true" {
		return nil
	}

	qIndex, _ := strconv.Atoi(player_data["q_index"])
	score, _ := strconv.Atoi(player_data["score"])
	startTS, _ := strconv.ParseInt(player_data["start_ts"], 10, 64)

	// 3️⃣ check correctness
	if correct {
		score++
		qIndex++
		data.Rdb.HIncrBy(ctx, key, "score", 1)
		data.Rdb.HIncrBy(ctx, key, "q_index", 1)
	}

	// 4️⃣ update time
	now := time.Now().UnixMilli()
	data.Rdb.HSet(ctx, key, "last_answer_ts", now)

	// 5️⃣ finished?
	if qIndex >= 15 {
		data.Rdb.HSet(ctx, key, "finished", true)

		elapsed := now - startTS
		finalScore := (score * 1_000_000_000) - int(elapsed)

		roomID := player_data["room_id"]
		data.Rdb.ZAdd(ctx, "room:"+roomID+":leaderboard", &redis.Z{
			Score:  float64(finalScore),
			Member: uid,
		})
	}

	return nil
}
