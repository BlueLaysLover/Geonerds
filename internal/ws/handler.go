package ws

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader1 = websocket.Upgrader{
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
	client.ReadPump()
}

