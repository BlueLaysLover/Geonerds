package data

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDB collection names.
const (
	ColUsers        = "users"
	ColMatchHistory = "match_history"
)

func UsersCol() *mongo.Collection {
	return Client.Database("geonerd").Collection(ColUsers)
}

func MatchHistoryCol() *mongo.Collection {
	return Client.Database("geonerd").Collection(ColMatchHistory)
}

// EnsureIndexes creates required MongoDB indexes at startup.
func EnsureIndexes(ctx context.Context) error {
	usersCol := UsersCol()

	// Unique index on uid
	_, err := usersCol.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "uid", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return err
	}

	// Index on rating (descending) for leaderboard queries
	_, err = usersCol.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "rating", Value: -1}},
	})
	if err != nil {
		return err
	}

	// Index on username for lookups
	_, err = usersCol.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "username", Value: 1}},
		Options: options.Index().SetUnique(true).SetSparse(true),
	})
	if err != nil {
		return err
	}

	matchCol := MatchHistoryCol()
	_, err = matchCol.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "finished_at", Value: -1}},
	})
	return err
}

// ---------------------------------------------------------------------------
// User CRUD
// ---------------------------------------------------------------------------

const DefaultRating = 1200

// FindOrCreateUser returns the existing user or creates a new one.
func FindOrCreateUser(ctx context.Context, uid, username, email string) (*models.User, error) {
	col := UsersCol()

	var user models.User
	err := col.FindOne(ctx, bson.M{"uid": uid}).Decode(&user)
	if err == nil {
		return &user, nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, err
	}

	// Create new user
	if username == "" {
		username = "Player_" + uid[:8]
	}
	now := time.Now()
	user = models.User{
		ID:          primitive.NewObjectID(),
		UID:         uid,
		Username:    username,
		Email:       email,
		Rating:      DefaultRating,
		BestStreaks: make(map[string]int),
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err = col.InsertOne(ctx, user)
	if err != nil {
		// Handle duplicate key (race condition)
		if mongo.IsDuplicateKeyError(err) {
			err = col.FindOne(ctx, bson.M{"uid": uid}).Decode(&user)
			return &user, err
		}
		return nil, err
	}

	return &user, nil
}

// GetUserByUID fetches a user by their UID.
func GetUserByUID(ctx context.Context, uid string) (*models.User, error) {
	col := UsersCol()
	var user models.User
	err := col.FindOne(ctx, bson.M{"uid": uid}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateRating updates a user's ELO rating and increments win/loss/draw.
func UpdateRating(ctx context.Context, uid string, newRating int, result string) error {
	col := UsersCol()
	update := bson.M{
		"$set": bson.M{
			"rating":     newRating,
			"updated_at": time.Now(),
		},
	}

	switch result {
	case "win":
		update["$inc"] = bson.M{"comp_wins": 1}
	case "loss":
		update["$inc"] = bson.M{"comp_losses": 1}
	case "draw":
		update["$inc"] = bson.M{"comp_draws": 1}
	}

	_, err := col.UpdateOne(ctx, bson.M{"uid": uid}, update)
	return err
}

// UpdateBestStreak updates the best streak for a mode if the new streak is higher.
func UpdateBestStreak(ctx context.Context, uid, modeID string, streak int) error {
	col := UsersCol()

	var user models.User
	err := col.FindOne(ctx, bson.M{"uid": uid}).Decode(&user)
	if err != nil {
		return err
	}

	if user.BestStreaks == nil {
		user.BestStreaks = make(map[string]int)
	}

	if streak > user.BestStreaks[modeID] {
		key := "best_streaks." + modeID
		_, err = col.UpdateOne(ctx, bson.M{"uid": uid}, bson.M{
			"$set": bson.M{key: streak, "updated_at": time.Now()},
		})
		return err
	}
	return nil
}

// IncrementPracticeScore adds delta to the user's total practice score.
func IncrementPracticeScore(ctx context.Context, uid string, delta int64) error {
	col := UsersCol()
	_, err := col.UpdateOne(ctx, bson.M{"uid": uid}, bson.M{
		"$inc": bson.M{"practice_score": delta},
		"$set": bson.M{"updated_at": time.Now()},
	})
	return err
}

// SaveMatchHistory persists a competitive match record.
func SaveMatchHistory(ctx context.Context, match models.MatchHistory) error {
	col := MatchHistoryCol()
	_, err := col.InsertOne(ctx, match)
	return err
}

// GetLeaderboard returns the top N users by rating.
func GetLeaderboard(ctx context.Context, limit int64) ([]models.LeaderboardRow, error) {
	col := UsersCol()

	opts := options.Find().SetSort(bson.D{{Key: "rating", Value: -1}}).SetLimit(limit)
	cursor, err := col.Find(ctx, bson.M{"rating": bson.M{"$gt": 0}}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var rows []models.LeaderboardRow
	rank := 1
	for cursor.Next(ctx) {
		var user models.User
		if err := cursor.Decode(&user); err != nil {
			continue
		}
		rows = append(rows, models.LeaderboardRow{
			Rank:     rank,
			UID:      user.UID,
			Username: user.Username,
			Rating:   user.Rating,
		})
		rank++
	}

	return rows, nil
}

// GetMatchHistory returns recent matches for a user.
func GetMatchHistory(ctx context.Context, uid string, limit int64) ([]models.MatchHistory, error) {
	col := MatchHistoryCol()
	filter := bson.M{
		"$or": []bson.M{
			{"player1_uid": uid},
			{"player2_uid": uid},
		},
	}
	opts := options.Find().SetSort(bson.D{{Key: "finished_at", Value: -1}}).SetLimit(limit)
	cursor, err := col.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var matches []models.MatchHistory
	for cursor.Next(ctx) {
		var m models.MatchHistory
		if err := cursor.Decode(&m); err != nil {
			continue
		}
		matches = append(matches, m)
	}
	return matches, nil
}

// GetUsernamesByUIDs returns a map of uid -> username for the given UIDs.
func GetUsernamesByUIDs(ctx context.Context, uids []string) (map[string]string, error) {
	col := UsersCol()
	cursor, err := col.Find(ctx, bson.M{"uid": bson.M{"$in": uids}}, options.Find().SetProjection(bson.M{"uid": 1, "username": 1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	result := make(map[string]string, len(uids))
	for cursor.Next(ctx) {
		var u struct {
			UID      string `bson:"uid"`
			Username string `bson:"username"`
		}
		if err := cursor.Decode(&u); err == nil {
			result[u.UID] = u.Username
		}
	}
	// Fallback for any missing UIDs
	for _, uid := range uids {
		if _, ok := result[uid]; !ok {
			result[uid] = "Player"
		}
	}
	return result, nil
}

// CheckUsernameAvailable returns true if the username is not already taken.
func CheckUsernameAvailable(ctx context.Context, username string) (bool, error) {
	col := UsersCol()
	count, err := col.CountDocuments(ctx, bson.M{"username": username})
	if err != nil {
		return false, err
	}
	return count == 0, nil
}

// SetUsername updates the username for a user by UID.
// Returns an error if the username is already taken (duplicate key).
func SetUsername(ctx context.Context, uid, username string) error {
	col := UsersCol()
	_, err := col.UpdateOne(ctx, bson.M{"uid": uid}, bson.M{
		"$set": bson.M{
			"username":   username,
			"updated_at": time.Now(),
		},
	})
	return err
}

func init() {
	log.Println("MongoDB repository module loaded")
}
