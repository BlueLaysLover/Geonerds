package ws

import (
	"fmt"
	"log"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var waitingQueue []*Client

func createGameRoom(player1 , player2*Client)*models.GameRoom{
	room:= &models.GameRoom{
		Code: GenerateRoomCode(4),
		Players: []primitive.ObjectID{player1.UserID , player2.UserID},
		Status: "active",
		CreatedAt: time.Now(),
	}
	// ab ye jo room bana hai , what to do with it ? hmm 

	return room
}







func Matchmake(client *Client) {
	if len(waitingQueue) == 0 {
		waitingQueue = append(waitingQueue, client)
		fmt.Println("queue was empty  , waiting for more players")
	} else {
		opponent := waitingQueue[0]
		waitingQueue = waitingQueue[1:]
		// Create game room with client & opponent

		log.Println("opponent is :" , opponent)
	}
}




