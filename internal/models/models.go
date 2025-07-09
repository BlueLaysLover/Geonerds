package models

import (
	"encoding/json"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)


type User struct {
    ID       primitive.ObjectID `bson:"_id,omitempty"`       
    Username     string             `bson:"username"`                
    Email    string             `bson:"email"`               
    Wins        int                `bson:"wins"`
    Losses      int                 `bson:"losses"`
}



type GameRoom struct {
    ID        primitive.ObjectID   `bson:"_id,omitempty"`
    Code      string               `bson:"code"`         
    Players   []primitive.ObjectID `bson:"players"`      
    Status    string               `bson:"status"`       // "waiting", "active", "finished"
    CreatedAt time.Time            `bson:"created_at"`
    StartedAt *time.Time           `bson:"started_at,omitempty"`
    EndedAt   *time.Time           `bson:"ended_at,omitempty"`
}


type FlagQuestion struct {
    ID            primitive.ObjectID `bson:"_id,omitempty"`
    FlagImageURL  string             `bson:"flag_image_url"`
    Options       []string           `bson:"options"`         // Four country names
    CorrectIndex  int                `bson:"correct_index"`   // 0 ,1  , 2, 3 
}


type GameSession struct{
    ID         primitive.ObjectID   `bson:"_id,omitempty"`
    RoomID     primitive.ObjectID   `bson:"room_id"`
    Questions  []FlagQuestion       `bson:"questions"`
    Answers    map[string][]int     `bson:"answers"`     // userID -> answer indices
    Scores     map[string]int       `bson:"scores"`      // userID -> score
    WinnerID   *primitive.ObjectID  `bson:"winner_id,omitempty"`
    StartedAt  time.Time            `bson:"started_at"`
    EndedAt    *time.Time           `bson:"ended_at,omitempty"`
    
}



type LeaderboardEntry struct {
    UserID    primitive.ObjectID `bson:"user_id"`
    Username  string             `bson:"username"`
    Wins      int                `bson:"wins"`
    Losses    int                `bson:"losses"`
    Rank      int                `bson:"rank"`
}



type Message struct{
    Type      string        `json:"type"`
    Data       json.RawMessage  `json:"data"`
}


type AnswerMessage struct{
    AnswerIdx   int `json:"answer_idx"`
    QuestionID  string `json:"questionid"`
}