package ws

import (
	"fmt"
	"log"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)


func createGameRoom(player1 , player2*Client)*models.GameRoom{
	room:= &models.GameRoom{
		Code: GenerateRoomCode(4),
		Players: []primitive.ObjectID{player1.UserID , player2.UserID},
		Status: "active",
		CreatedAt: time.Now(),
	}
	return room
}


func (h * HubStruct) MatchMaker(){
	for {
		player1:= <-h.MatchQueue

		select{
		case player2:= <-h.MatchQueue:
		
			
			room:= createGameRoom(player1 , player2)			
			roomMsg:= fmt.Sprintf("Game Room Created %s" , room.Code)

			// give room code info to players individually here
			select {
            case player1.Send <- []byte(roomMsg):
            default:
                log.Println("Failed to send room info to player1")
            }
            
            select {
            case player2.Send <- []byte(roomMsg):
            default:
                log.Println("Failed to send room info to player2")
            }
            
		case <-time.After(10*time.Second):
			// no player found for 10 seconds , bot lao yaa disconnect

			h.MatchQueue<-player1
			log.Println("Matchmaking timeout ")
			

		}
	}

}







