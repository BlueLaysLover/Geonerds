package ws

import (
	"log"
	"sync"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

// implements websocket hub
type HubStruct struct {
	Clients    map[*models.Client]bool
	Broadcast  chan []byte
	Register   chan *models.Client
	Unregister chan *models.Client
	MatchQueue chan *models.Client
	PublicRooms map[string]*models.GameRoom
	PrivateRooms map[string]*models.GameRoom
	mu 			sync.RWMutex
}


var Hub = &HubStruct{
	Clients:    make(map[*models.Client]bool),
	Broadcast:  make(chan []byte, 256 ),
	Register:   make(chan *models.Client , 256 ),
	Unregister: make(chan *models.Client , 256 ),
	MatchQueue: make(chan *models.Client , 256),
	PrivateRooms: make(map[string]*models.GameRoom),
	PublicRooms: make(map[string]*models.GameRoom),	
	mu : sync.RWMutex{},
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
