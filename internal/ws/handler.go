// This file upgrades the conn to ws , and registers the client into the Hub , also starts
// writepump , readpump for effective communication

package ws

import (
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

var upgrader1 = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

var GlobalConnectionHub = NewConnectionHub()

func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader1.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	client := &models.Client{
		ID:   uuid.NewString(), // this should be firebase uid eventually
		Conn: conn,
		Send: make(chan []byte, 256),
	}
	GlobalConnectionHub.Register <- client

	log.Println("client send to the global hub register channel")

	newclient := &WSClient{
		Client: *client,
	}

	go newclient.WritePump()
	go newclient.ReadPump()

	time.Sleep(time.Second * 1)

}
