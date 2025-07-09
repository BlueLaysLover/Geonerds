package ws

import (
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func StartGame(roomCode string) *models.GameSession {

	questions := LoadFlagQuestions()
	return &models.GameSession{
		RoomID:    primitive.NewObjectID(),
		Questions: questions,
		Answers:   make(map[string][]int),
		Scores:    make(map[string]int),
		StartedAt: time.Now(),
	}
}

func LoadFlagQuestions() []models.FlagQuestion {
	// mock function
	return []models.FlagQuestion{}
}




