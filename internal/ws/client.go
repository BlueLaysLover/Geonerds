package ws

import (
	"fmt"
	"log"

	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// handles a single websocket connection , read write into websocket happens here

type Client struct {
	Conn     *websocket.Conn
	UserID   primitive.ObjectID
	RoomCode string
	Send     chan []byte 
}


// read from the websocket stream
func (c *Client) ReadPump() {
	defer c.Conn.Close()
	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}
		fmt.Println("reading from the stream " , string(message))
		
	}

}

// write into the websocket stream 
func (c *Client) WritePump() {
	defer c.Conn.Close()

	for msg:= range c.Send{
		err:= c.Conn.WriteMessage(websocket.TextMessage , msg)
		if err!=nil{
			log.Println("Error writing into websockets ")
			break
		}
		
	}
}
