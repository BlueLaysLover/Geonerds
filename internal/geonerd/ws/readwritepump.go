package ws

import (
	"context"
	"encoding/json"
	"log"
	"time"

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
		if c.Client.ID == "" {
			log.Println("Client ID is empty, skipping message processing")
			continue
		}
		log.Println("Reading WS ", c.Client.ID)

		var msg models.Message
		if err := json.Unmarshal((message), &msg); err != nil {
			log.Println("Error unmarshalling message:", err)
			continue
		}

		switch msg.Type {

		case "join_matchmaking":
			if c.Client.RoomCode != "" {
				log.Println("Client is already in a room, skipping message processing")
				// maybe send an error message back to the client , idk
				continue
			}

			if c.Client.InQueue != "" {
				log.Println("Client is already in the matchmaking queue, skipping message processing")
				continue
			}

			ctx, _ := context.WithTimeout(context.Background(), 5*time.Second)

			game := msg.Game

			err := GlobalMatchmakerHub.Enqueue(ctx, game, c.Client)
			if err != nil {
				log.Println("Error enqueuing client:", err)

				continue
			}
			ack := models.Message{
				Type:    "QueueJoined",
				Game:    game,
				Payload: json.RawMessage(`{"message": "You have been added to the matchmaking queue."}`),
			}
			ackBytes, _ := json.Marshal(ack)
			c.Client.Send <- ackBytes

		case "leave_matchmaking":
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			err := GlobalMatchmakerHub.Dequeue(ctx, msg.Game, c.Client)
			if err != nil {
				log.Println("Error dequeuing client:", err)
				continue
			}

			ack := models.Message{
				Type:    "QueueLeft",
				Game:    msg.Game,
				Payload: json.RawMessage(`{"message": "You have been removed from the matchmaking queue."}`),
			}
			ackBytes, _ := json.Marshal(ack)
			c.Client.Send <- ackBytes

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
