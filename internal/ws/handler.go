// This file upgrades the conn to ws , and registers the client into the Hub , also starts 
// writepump , readpump for effective communication	


package ws

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

var upgrader1 = websocket.Upgrader{
	ReadBufferSize: 1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool { return true },
}

func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader1.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	client := &models.Client{
		Conn: conn,
		Send: make(chan []byte , 256 ),
	}
	Hub.Register <- client

	go client.WritePump()
	go client.ReadPump()

	time.Sleep(time.Second*1)
	// Hub.Broadcast<- []byte("Hey there new client , this is your backend speaking")
	
	// log.Println("write done read done , broadcast done ")
	// client.Send<- []byte("everything done right , kindly confirm?")


}

