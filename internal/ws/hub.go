package ws

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

// implements websocket hub
type HubStruct struct {
	// client management here 
	Clients    map[*models.Client]bool
	clientsMu  sync.RWMutex


	// Comm channels here 
	Broadcast  chan []byte
	Register   chan *models.Client
	Unregister chan *models.Client
	MatchQueue chan *models.Client

	// private room management here 
	PrivateRooms map[string]*models.GameRoom
	PrivateRoomsMu 			sync.RWMutex

	// public room management here 
	PublicRooms map[string]*models.GameRoom
	PublicRoomsMu 			sync.RWMutex
	
	// q-uwu based matchmaking 

	waitingPlayers []*models.Client
	queueMu	sync.RWMutex

	queueTimer *time.Timer

	WaitDuration time.Duration // wait like 15 seonds then game begins
	
	maxPlayers int 

	minPlayers int 


}



var Hub = &HubStruct{
	Clients:    make(map[*models.Client]bool),
	Broadcast:  make(chan []byte, 256 ),
	Register:   make(chan *models.Client , 256 ),
	Unregister: make(chan *models.Client , 256 ),
	MatchQueue: make(chan *models.Client , 256),
	PrivateRooms: make(map[string]*models.GameRoom),
	PublicRooms: make(map[string]*models.GameRoom),	
	PrivateRoomsMu : sync.RWMutex{},
	PublicRoomsMu : sync.RWMutex{},	
	maxPlayers: 5,
	minPlayers: 2,
	WaitDuration: 15,
	
}


func (h *HubStruct) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Clients[client] = true
			log.Println("Client registered ")

			h.MatchQueue<- client




		case client := <-h.Unregister:
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)		

				// close the clients send channels 
				close(client.Send)

				// but to remove client , remove from where active rooms ? 
				// is he in queue , will comeback to this later 
	
			}

		case message := <-h.Broadcast:

			for client := range h.Clients {
				select{
				
				case client.Send <- message:

				default:
				// if client sends channel is blocked then deadlocks ... 

					close(client.Send)
					delete(h.Clients , client)
					log.Println("Client broadcast send failed  , unregistering")
				
			}}
		
		

		case clientToMatch := <-h.MatchQueue:
			log.Println("Client recieved for matchmaking")
			
			room , err := h.MatchmakePlayer(clientToMatch)

			if err!=nil{
				// no immediate room found , added to queue 
				log.Println("what is the error " , err)
				log.Println("This is the matchqueue present now " , h.MatchQueue)
				
				fmt.Printf("Number of players in queue: %d\n", len(h.waitingPlayers))
				for _, player := range h.waitingPlayers {
					fmt.Println("Player:", player.UserID)
				}

				log.Println("Matchmaking not found , added to queue")
				
				clientToMatch.Send <- []byte("Youve been added to the matchmaking , joining room failed")

			}else {
				// client added to room immediately

				log.Printf("Matchmaking done , joined room %s " , room.Code)
				
				clientToMatch.Send <- []byte(fmt.Sprintf("Added to room  %s " , room.Code))


			}

	}
}}
