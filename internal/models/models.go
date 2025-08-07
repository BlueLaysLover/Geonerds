package models

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Client struct {
	Conn     *websocket.Conn
	UserID   primitive.ObjectID
	RoomCode string
	Send     chan []byte 
}
// read from the websocket stream
func (c *Client) ReadPump() {
	defer c.Conn.Close()
	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}
		fmt.Println("reading from the stream " , string(message))	
	}
}
// write into the websocket stream 
func (c Client) WritePump() {
	defer c.Conn.Close()
	for msg:= range c.Send{
		err:= c.Conn.WriteMessage(websocket.TextMessage , msg)
		if err!=nil{
			log.Println("Error writing into websockets ")
			break
		}
		
	}
}





type User struct {
    ID       primitive.ObjectID `bson:"_id,omitempty"`       
    Username     string             `bson:"username"`                
    Email    string             `bson:"email"`               
    Wins        int                `bson:"wins"`
    Losses      int                 `bson:"losses"`
    Draws        int                  `bson:"draws"`
}

type GameRoom struct {
    ID        primitive.ObjectID   `bson:"_id,omitempty"`   
    Code      string               `bson:"code"`     
    MaxPlayers int                  `bson:"maxplayers"`
    CreatorID  primitive.ObjectID   `bson:"creator"`            
    PlayerIDs   []primitive.ObjectID `bson:"players"` 
    Players     []*Client                
    Status    string               `bson:"status"`       // "waiting", "active", "finished"
    IsPrivate   bool                `bson:"isprivate"`    
    CreatedAt time.Time            `bson:"created_at"`
    StartedAt *time.Time           `bson:"started_at,omitempty"`
    EndedAt   *time.Time           `bson:"ended_at,omitempty"`
}



type FlagQuestion struct {
    FlagImageURL  string             `json:"flag_image_url"`
    Options       []string           `json:"options"`         // Four country names
    CorrectIndex  int                `json:"correct_index"`   // 0 ,1 , 2, 3 
    CorrectAnswer string              `json:"correct_answer"` 
    CountryCode    string             `json:"countrycode"`
}

type GameSession struct{
    ID         primitive.ObjectID   `bson:"_id,omitempty"`
    RoomCode   string                `bson:"roomcode"`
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


type Country struct {
    Code string `json:"code"`
    Name string `json:"name"`
}
