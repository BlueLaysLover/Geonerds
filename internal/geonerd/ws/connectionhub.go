package ws

import (
	"log"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

type ConnectionHub struct {
	Clients    map[string]*models.Client
	Register   chan *models.Client
	Unregister chan *models.Client
}

func NewConnectionHub() *ConnectionHub {
	return &ConnectionHub{
		Clients:    make(map[string]*models.Client),
		Register:   make(chan *models.Client),
		Unregister: make(chan *models.Client),
	}
}

func (h *ConnectionHub) Run() {
	for {
		select {
		case c := <-h.Register:
			h.Clients[c.ID] = c
			log.Println("Client registered with ID: ", c.ID)

		case c := <-h.Unregister:

			//logic to remove the client from the room /queue idk 

			delete(h.Clients, c.ID)
			close(c.Send)
			log.Println("Client unregistered plus channel closed ")
		}
	}
}