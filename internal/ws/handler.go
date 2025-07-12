package ws

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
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
	log.Println("websocket upgradation done" )

	client := &Client{
		Conn: conn,
		Send: make(chan []byte),
	}
	Hub.Register <- client

	go client.WritePump()
	go client.ReadPump()

	time.Sleep(time.Second*1)
	Hub.Broadcast<- []byte("Hey there new client , this is your backend speaking")

}

