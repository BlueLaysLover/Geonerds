package models

import (
	"encoding/json"

	"time"

	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Client struct {
	ID   string          // unique id for client connection , UID from firebase
	Conn *websocket.Conn // Websocket connection for this client

	UserID primitive.ObjectID // Maybe mongoDB reference to the user document

	RoomCode string      // current room code the client is in  , can be empty if not in any room.
	Send     chan []byte // channel to send messages to the client

	// websocket
	InQueue string `bson:"inqueue"` // will store the "game" , client requested to queue in .

	InRoom string `bson:"inroom"` // will store the "roomid" , client requested to join , RoomCode is the next state after joining.
}

type Message struct {
	Type    string          `json:"type"`
	Game    string          `json:"game"`
	RoomID  string          `json:"room_id"`
	Payload json.RawMessage `json:"payload"`
}

type AnswerSubmissionPayload struct {
	QuestionIndex int    `json:"question_index"`
	Answer        string `json:"answer"`
}

type User struct {
	ID       primitive.ObjectID `bson:"_id,omitempty"`
	Username string             `bson:"username"`
	Email    string             `bson:"email"`
	Wins     int                `bson:"wins"`
	Losses   int                `bson:"losses"`
	Draws    int                `bson:"draws"`
}

type GameRoom struct {
	ID         primitive.ObjectID   `bson:"_id,omitempty"`
	GameType   string               `bson:"gametype"`
	Code       string               `bson:"code"`
	MaxPlayers int                  `bson:"maxplayers"`
	CreatorID  primitive.ObjectID   `bson:"creator"`
	PlayerIDs  []primitive.ObjectID `bson:"players"`
	Players    []*Client            `bson:"-"`
	Status     string               `bson:"status"`    // "waiting", "active", "finished"
	IsPrivate  bool                 `bson:"isprivate"` //invite only rooms ?
	CreatedAt  time.Time            `bson:"created_at"`
	ExpiresAt  time.Time            `bson:"expires_at"`
}

type Room struct {
	ID         string             // runtime id for ws handler and shit
	GameRoomID primitive.ObjectID // db reference of this
	GameType   string
	Clients    map[string]*Client
	Broadcast  chan []byte
}

type FlagQuestion struct {
	FlagImageURL  string   `json:"flag_image_url"`
	Options       []string `json:"options"`       // Four country names
	CorrectIndex  int      `json:"correct_index"` // 0 ,1 , 2, 3
	CorrectAnswer string   `json:"correct_answer"`
	CountryCode   string   `json:"countrycode"`
}

type GameSession struct {
	ID        primitive.ObjectID  `bson:"_id,omitempty"`
	RoomCode  string              `bson:"roomcode"`
	Questions []FlagQuestion      `bson:"questions"`
	Answers   map[string][]int    `bson:"answers"` // userID -> answer indices
	Scores    map[string]int      `bson:"scores"`  // userID -> score
	WinnerID  *primitive.ObjectID `bson:"winner_id,omitempty"`
	StartedAt time.Time           `bson:"started_at"`
	EndedAt   *time.Time          `bson:"ended_at,omitempty"`
}

type LeaderboardEntry struct {
	UserID   primitive.ObjectID `bson:"user_id"`
	Username string             `bson:"username"`
	Wins     int                `bson:"wins"`
	Losses   int                `bson:"losses"`
	Rank     int                `bson:"rank"`
}

type AnswerMessage struct {
	AnswerIdx  int    `json:"answer_idx"`
	QuestionID string `json:"questionid"`
}

type Country struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
