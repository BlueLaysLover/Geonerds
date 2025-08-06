package ws

import (
	"errors"
	"log"
	"math/rand"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)



const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func GenerateRoomCode(length int) string {
	code := make([]byte, length)
	for i := range code {
		code[i] = charset[rand.Intn(len(charset))]
	}
	return string(code)
}

// UTILS FOR FLAG-GUESSER , BAAD MAI AUR GAMES ADD KARNE PADE ,cleaning of code #dalit
// Helper function to generate incorrect options
func GenerateIncorrectOptions(correctCountry models.Country, usedCountries map[string]bool, count int) []string {
	var options []string
	attempts := 0
	maxAttempts := len(data.Countries) * 2
	
	for len(options) < count && attempts < maxAttempts {
		randomCountry := data.Countries[rand.Intn(len(data.Countries))]
		
		// Skip if it's the correct country or already used
		if randomCountry.Code != correctCountry.Code && !usedCountries[randomCountry.Code] {
			options = append(options, randomCountry.Name)
			usedCountries[randomCountry.Code] = true
		}
		attempts++
	}
	
	return options
}
// Helper function to shuffle options and return correct index
func ShuffleAndGetCorrectIndex(options []string, correctAnswer string) int {
	// Fisher-Yates shuffle
	for i := len(options) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		options[i], options[j] = options[j], options[i]
	}
	
	// Find the correct index after shuffling
	for i, option := range options {
		if option == correctAnswer {
			return i
		}
	}
	
	return 0 // Fallback (shouldn't happen)
}



func (h * HubStruct)CreatePrivateRoom(creatorID * primitive.ObjectID , creator * models.Client)*models.GameRoom{
	code:= GenerateRoomCode(4)

	room:= &models.GameRoom{
		Code: code,
		Players: []*models.Client{creator},
		MaxPlayers: 5,
		CreatorID: *creatorID,
		IsPrivate: true,
		Status: "waiting",
	}

	Hub.PrivateRoomsMu.Lock()
	Hub.PrivateRooms[code] = room
	Hub.PrivateRoomsMu.Unlock()
	
	log.Printf("Private room %s created by %s \n" , code , creatorID)


	return room 
}


func (h * HubStruct) JoinPrivateRoom(client *models.Client , code string) error{

	Hub.PrivateRoomsMu.RLock()
	room , exists := Hub.PrivateRooms[code]
	Hub.PrivateRoomsMu.RUnlock()


	if !exists || len(room.Players)==5{
		return errors.New(" Cannot Join Room or room does not exist")

	}

	Hub.PrivateRoomsMu.Lock()
	defer Hub.PrivateRoomsMu.Unlock()

	if len(room.Players) ==5 {
		return errors.New("Room is Full")
	}

	room.Players= append(room.Players, client)
	// update clients room code now 
	client.RoomCode = room.Code

	log.Printf("Client %s joined private room %s \n" , client.UserID.Hex() ,code)
	
	return nil 
}



// this function tries to join an existing random public room and if none are available 
// it creates a new one 


func (h * HubStruct) JoinRandomRoom(client *models.Client)*models.GameRoom{
	
	Hub.PublicRoomsMu.Lock()
	defer Hub.PublicRoomsMu.Unlock()


	for _ , room:= range Hub.PublicRooms{
		if room.Status=="waiting" && len(room.Players) < room.MaxPlayers{
			
			room.Players = append(room.Players , client)
			client.RoomCode  = room.Code

			log.Printf("Client joined existing random room %s " , room.Code)
			
			return room

		}
	}

	// if no available rooms then create a random room 

	code := GenerateRoomCode(4)
	room := &models.GameRoom{
		Code: code,
		Players: []*models.Client{client},
		MaxPlayers: 5,
		IsPrivate: false,
		CreatorID: client.UserID,
		CreatedAt: time.Now(),
	}

	Hub.PublicRooms[code] = room
	log.Println("NO RANDOM ROOMS OPEN , CREATED A NEW ONE ")

	return room
	
}


// utils for handling handlequeuedplayer method 

func (h* HubStruct) flushQueue(){
	h.queueMu.Lock()
	defer h.queueMu.Unlock()

	h.flushQueueLocked()
}


func (h* HubStruct) flushQueueLocked(){
	n:= len(h.waitingPlayers)
	
	if n < h.minPlayers{
		log.Println("n is less than h.minplayers , returning from flushqueuelocked")	
		return 
	}
	if n> h.maxPlayers{
		n = h.maxPlayers
	}


	group := h.waitingPlayers[:n]
	h.waitingPlayers = h.waitingPlayers[n:] // remaining players in queue

	// create and register the new room now 

	code:= GenerateRoomCode(4)
	room:= &models.GameRoom{
		Code: code,
		Players: group,
		MaxPlayers: h.maxPlayers,
		IsPrivate: false,
		Status: "waiting",
		CreatedAt: time.Now(),
	
	}


	h.PublicRoomsMu.Lock()
	h.PublicRooms[code] = room
	h.PublicRoomsMu.Unlock()

	// update room code for all the players who joined this 

	for _ , player := range group{
		player.RoomCode = room.Code

		log.Printf("Player %s assigned a new room %s from queue" , player.UserID.Hex() , room.Code)

	}

	 go StartGame(room.Code) 
	// dont start game here , start when max players are hit or user voted for "waiting" - to "active /ready idk 
	                  

	log.Printf("New public room %s created from queue with %d players" , code , n)

}


func ( h * HubStruct) HandleQueuedPlayer(player * models.Client){
	h.queueMu.Lock()
	defer h.queueMu.Unlock()
	
	h.waitingPlayers = append(h.waitingPlayers, player)

	count:= len(h.waitingPlayers)



	// if this is the first player in the queue , start a timer to flush the queue 
	// by doing so , this ensures that even if there are not enough players to join  , a game will 
	// eventually start with the available players after waiting period
	
	if count==1{
		log.Println("First player in the queue added ")	

		
		if h.queueTimer!=nil{
			h.queueTimer.Stop() // any previous timer , stop it 
		}


		h.queueTimer = time.AfterFunc(h.WaitDuration , func() {
			h.flushQueue()	
		})




	} else if count >= h.minPlayers{
		
		if h.queueTimer!=nil{

			h.queueTimer.Stop()

			log.Println("stop the timer , as enough players and flushing now")
		}
			
		h.flushQueueLocked()

	}

}


