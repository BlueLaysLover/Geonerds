package ws

import (
	"encoding/json"
	"log"

	"github.com/gorilla/websocket"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

type WSClient struct {
	Client *models.Client
}

// read from the websocket stream
func (c *WSClient) ReadPump() {
	defer func() {
		log.Println("Closing the connection from readpump ")

		GlobalConnectionHub.Unregister <- c.Client

	}()
	for {
		_, message, err := c.Client.Conn.ReadMessage()
		if err != nil {
			break
		}
		log.Println("reading from the ws")

		var msg models.Message
		if err := json.Unmarshal((message), &msg); err != nil {
			log.Println("Error unmarshalling message:", err)
			continue
		}

		switch msg.Type {
		case "join_matchmaking":
			

		case "leave_matchmaking":

			
		}
	}
}

// write into the websocket stream
func (c *WSClient) WritePump() {
	for msg := range c.Client.Send {
		err := c.Client.Conn.WriteMessage(websocket.TextMessage, msg)
		if err != nil {
			log.Println("Error writing into websockets ")
			break
		}

	}
}
