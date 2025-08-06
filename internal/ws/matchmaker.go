package ws

import (
	"fmt"
	"log"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

// this matchmaker is hardcoded for 2 players only , i can increase the player count by adding
// create-a-private-room , join-a-private-room , join-a-random room , but should I do it ?
// then GameSession and GameRoom mai jo players field wo hamesha 2 to nhi hogi hmm
// what should I do ?
// max 5 players , with join-a-random-room , and create + join private , man this is the last change
// BRO STICK WITH THE MVP come on - aise to nhi ho payga

// bahut complexity hai ismai , stick with 1v1 as of now baad mai dekhte

// nahh 5 it is

// currently this function is dealing with only public rooms , will add the private rooms logic after wards
func (h * HubStruct) MatchmakePlayer (client *models.Client) (*models.GameRoom , error){

	h.PublicRoomsMu.Lock()
		
	// try to join a random non full room 

	for _ , room := range h.PublicRooms{

		if room.Status == "waiting" && len(room.Players) < room.MaxPlayers{
			room.Players = append(room.Players, client)
			client.RoomCode = room.Code	
			
			h.PublicRoomsMu.Unlock()

			return room , nil

		}
	}


	// if no available rooms were found , add the player to the matchmaking queue 

	h.PublicRoomsMu.Unlock()

	log.Println("tried MatchMakePlayer , no Public rooms available so creating one")
	
	h.HandleQueuedPlayer(client) // this function have its own locking , so unlock before 

	return nil , fmt.Errorf("no immediate room found ")


}





