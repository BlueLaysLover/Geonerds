package ws

import (
	"encoding/json"
	"log"

	"github.com/gorilla/websocket"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

type WSClient struct {
	Client models.Client
}

// read from the websocket stream
func (c *WSClient) ReadPump() {
	defer func() {
		log.Println("Closing the connection from readpump ")

		GlobalConnectionHub.Unregister <- &c.Client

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
			log.Println("Client requested to join matchmaking for game:", msg.Game)
			room := GlobalMatchmakerHub.Enqueue(msg.Game, &c.Client)
			if room != nil {
				notification := models.Message{
					Type:   "match_found",
					RoomID: room.ID,
					Game:   room.GameType,
				}

				notificationBytes, _ := json.Marshal(notification)
				c.Client.Send <- notificationBytes
				log.Println("Match found! Notified client about room ID:", room.ID)
			}

		case "leave_matchmaking":
			log.Println("Client requested to leave matchmaking for game:", msg.Game)

			// leave matchmaking logic
			// queue se hatana hai , GlobalMatchmakerHub.Remove(c.Client)
			GlobalMatchmakerHub.Remove(&c.Client)
			ack := models.Message{
				Type: "left_matchmaking",
			}
			ackBytes, _ := json.Marshal(ack)
			c.Client.Send <- ackBytes
			log.Println("Client has left the matchmaking queue.")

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
