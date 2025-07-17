package ws

import (
	"fmt"
	"log"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)


func createGameRoom(player1 , player2*models.Client)*models.GameRoom{
	room:= &models.GameRoom{
		Code: GenerateRoomCode(4),
		PlayerIDs: []primitive.ObjectID{player1.UserID , player2.UserID},
		Status: "active",
		CreatedAt: time.Now(),
	}
	return room
}

// this matchmaker is hardcoded for 2 players only , i can increase the player count by adding 
// create-a-private-room , join-a-private-room , join-a-random room , but should I do it ? 
// then GameSession and GameRoom mai jo players field wo hamesha 2 to nhi hogi hmm 
// what should I do ?
// max 5 players , with join-a-random-room , and create + join private , man this is the last change 
// BRO STICK WITH THE MVP come on - aise to nhi ho payga 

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

			// match start here , StartGame call karo redis mai answer store karwao 
			StartGame(room.Code)
            
		case <-time.After(10*time.Second):
			// no player found for 10 seconds , bot lao yaa disconnect

			h.MatchQueue<-player1
			log.Println("Matchmaking timeout ")
			

		}
	}

}







