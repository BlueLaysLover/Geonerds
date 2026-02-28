package geonerd

import "fmt"

// Redis key prefixes used by the GeoNerd engine.
const (
	roomPrefix       = "geonerd:room:"
	practicePrefix   = "geonerd:practice:"
	leaderboardPrefx = "geonerd:leaderboard:"
	pubsubPrefix     = "geonerd:pubsub:"
)

// RoomKey returns the hash key for room metadata.
func RoomKey(roomID string) string {
	return roomPrefix + roomID
}

// RoomPlayersKey returns the set of player UIDs in a room.
func RoomPlayersKey(roomID string) string {
	return roomPrefix + roomID + ":players"
}

// RoomReadyKey returns the set of ready player UIDs.
func RoomReadyKey(roomID string) string {
	return roomPrefix + roomID + ":ready"
}

// RoomScoresKey returns the hash of uid -> total score for the room.
func RoomScoresKey(roomID string) string {
	return roomPrefix + roomID + ":scores"
}

// RoomFinishedKey returns the set of finished player UIDs in a room.
func RoomFinishedKey(roomID string) string {
	return roomPrefix + roomID + ":finished"
}

// RoomPlayerStateKey returns the hash key for per-player state in a room.
func RoomPlayerStateKey(roomID, uid string) string {
	return roomPrefix + roomID + ":player:" + uid
}

// RoomPlayerQuestionKey returns the hash key for the active player question.
func RoomPlayerQuestionKey(roomID, uid string) string {
	return roomPrefix + roomID + ":player:" + uid + ":question"
}

// RoomPlayerAnswersKey returns the hash key for player answers by question index.
func RoomPlayerAnswersKey(roomID, uid string) string {
	return roomPrefix + roomID + ":player:" + uid + ":answers"
}

// RoomPlayerAnsweredKey returns the set key tracking answered question indices.
func RoomPlayerAnsweredKey(roomID, uid string) string {
	return roomPrefix + roomID + ":player:" + uid + ":answered"
}

// RoomStreaksKey returns the hash of uid -> streak count for the room.
func RoomStreaksKey(roomID string) string {
	return roomPrefix + roomID + ":streaks"
}

// RoomRoundKey returns the hash for a specific round in a room.
// Legacy: the GeoNerd engine now runs per-player questions asynchronously.
func RoomRoundKey(roomID string) string {
	return fmt.Sprintf("%s%s:round:", roomPrefix, roomID)
}

// RoomRoundAnswersKey returns the hash for storing answers of a round.
func RoomRoundAnswersKey(roomID string) string {
	return fmt.Sprintf("%s%s:round:answers", roomPrefix, roomID)
}

// RoomRoundAnsweredKey returns the set to track which users answered a round.
func RoomRoundAnsweredKey(roomID string) string {
	return fmt.Sprintf("%s%s:round:answered", roomPrefix, roomID)
}

// RoomLeaderboardKey returns the room-scoped leaderboard.
func RoomLeaderboardKey(roomID string) string {
	return roomPrefix + roomID + ":leaderboard"
}

// RoomQuestionsKey returns the list key for pre-loaded questions in a room.
func RoomQuestionsKey(roomID string) string {
	return roomPrefix + roomID + ":questions"
}

// RoomUsedQuestionsKey returns a set of question IDs used in a room.
func RoomUsedQuestionsKey(roomID string) string {
	return roomPrefix + roomID + ":used_questions"
}

// RoomsDeadlinesKey returns the global sorted set of active room deadlines.
func RoomsDeadlinesKey() string {
	return roomPrefix + "deadlines"
}

// PracticeStateKey returns the hash key for practice state.
func PracticeStateKey(uid string) string {
	return practicePrefix + uid + ":state"
}

// PracticeQuestionKey returns the hash key for the active practice question.
func PracticeQuestionKey(uid string) string {
	return practicePrefix + uid + ":question"
}

// LeaderboardGlobalKey returns the global leaderboard sorted set key.
func LeaderboardGlobalKey() string {
	return leaderboardPrefx + "global"
}

// LeaderboardDailyKey returns the daily leaderboard sorted set key.
func LeaderboardDailyKey(dateKey string) string {
	return leaderboardPrefx + "daily:" + dateKey
}

// LeaderboardRoomKey returns the room leaderboard sorted set key.
func LeaderboardRoomKey(roomID string) string {
	return leaderboardPrefx + "room:" + roomID
}

// LeaderboardPracticeKey returns the practice leaderboard sorted set key.
func LeaderboardPracticeKey() string {
	return leaderboardPrefx + "practice"
}

// PubSubRoomChannel returns the pub/sub channel for a room.
func PubSubRoomChannel(roomID string) string {
	return pubsubPrefix + "room:" + roomID
}

// PubSubLeaderboardChannel returns the pub/sub channel for a leaderboard.
func PubSubLeaderboardChannel(scope string) string {
	return pubsubPrefix + "leaderboard:" + scope
}
