package ws

import (
	"context"
	"log"
	"time"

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

			// if c.InRoom != "" {
			// the user was in a room before disconnecting
			// the player can reconnect , removing from the room is not a good decision imo
			// }

			// what if the user was in queue and then he left ,
			// remove him from the queue as well ,but which game ??

			// the user was in the queue before disconnecting

			ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)
			err := GlobalMatchmakerHub.Dequeue(ctx, c.InQueue, c)
			if err != nil {
				log.Println("Error dequeuing client:", err)

				// if c.RoomCode != "" {
				// 	// the user was in a room before disconnecting

				// 	// will add it later , when is h.Unregister is called btw??

			}
			delete(h.Clients, c.ID)
			close(c.Send)
			log.Println("Client unregistered plus channel closed ")
		}
	}
}
