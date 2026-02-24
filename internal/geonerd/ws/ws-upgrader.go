package ws

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

var upgrader1 = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

var GlobalConnectionHub *ConnectionHub

// This function handles the websocket connection upgrade and checks for token/uid based on the enviroment.
func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	log.Println("Received WebSocket connection request")
	var uid string
	if os.Getenv("ENV") == "DEV" {
		uid = r.URL.Query().Get("uid")
		if uid == "" {
			log.Println("Missing uid query parameter in DEV mode")
			http.Error(w, "missing uid query parameter", http.StatusBadRequest)
			return
		}

		// doing this for testing purpose in dev mode , in prod we will get the uid from the token and verify the token as well

		conn, err := upgrader1.Upgrade(w, r, nil)
		if err != nil {
			log.Println("WebSocket upgrade error:", err)
			return
		}

		client := &models.Client{
			ID:   uid, // this should be firebase uid eventually
			Conn: conn,
			Send: make(chan []byte, 256),
		}
		GlobalConnectionHub.Register <- client

		log.Println("client send to the global hub register channel")

		newclient := &WSClient{
			Client: client,
		}

		go newclient.WritePump()
		go newclient.ReadPump()

	} else {
		// in production , check for token , and get uid from it
		token := r.URL.Query().Get("token")
		if token == "" {
			log.Println("Missing token query parameter in PROD mode")
			http.Error(w, "missing token query parameter", http.StatusBadRequest)
			return
		}

		// verify the token and extract uid (this is a placeholder, implement your token verification logic here)

		// extract uid from token here

		conn, err := upgrader1.Upgrade(w, r, nil)
		if err != nil {
			log.Println("WebSocket upgrade error:", err)
			return
		}

		client := &models.Client{
			ID:   uid, // this should be firebase uid eventually
			Conn: conn,
			Send: make(chan []byte, 256),
		}
		GlobalConnectionHub.Register <- client

		log.Println("client send to the global hub register channel")

		newclient := &WSClient{
			Client: client,
		}

		go newclient.WritePump()
		go newclient.ReadPump()

		time.Sleep(time.Second * 1)

	}
}
