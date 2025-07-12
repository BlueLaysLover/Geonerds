package ws

import (
	"log"
)

// implements websocket hub
type HubStruct struct {
	Clients    map[*Client]bool
	Broadcast  chan []byte
	Register   chan *Client
	Unregister chan *Client
	MatchQueue chan *Client
}


var Hub = &HubStruct{
	Clients:    make(map[*Client]bool),
	Broadcast:  make(chan []byte, 256 ),
	Register:   make(chan *Client , 256 ),
	Unregister: make(chan *Client , 256 ),
	MatchQueue: make(chan * Client , 256),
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
