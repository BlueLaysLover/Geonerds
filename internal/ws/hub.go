package ws

import (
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
				close(client.Send)
			}



		case message := <-h.Broadcast:
			for client := range h.Clients {
				client.Send <- message
			}


		
		}
	}
}
