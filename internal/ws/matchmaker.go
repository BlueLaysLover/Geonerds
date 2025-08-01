package ws

import (
	"time"
)

// this matchmaker is hardcoded for 2 players only , i can increase the player count by adding
// create-a-private-room , join-a-private-room , join-a-random room , but should I do it ?
// then GameSession and GameRoom mai jo players field wo hamesha 2 to nhi hogi hmm
// what should I do ?
// max 5 players , with join-a-random-room , and create + join private , man this is the last change
// BRO STICK WITH THE MVP come on - aise to nhi ho payga

// bahut complexity hai ismai , stick with 1v1 as of now baad mai dekhte

// nahh 5 it is

func (h * HubStruct) MatchMaker(){

	ticker := time.NewTicker(5*time.Second)
	defer ticker.Stop()



	for {
		select {
		
		case player:= <-h.MatchQueue :
		
		
		
		}

	}

}






