package ws

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/websocket"
	"github.com/sharmaurvik/Flags-Guesser.git/data"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

var GlobalConnectionHub *ConnectionHub

// HandleWebSocket upgrades HTTP to WebSocket, authenticates, and registers the client.
func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	var uid string

	if os.Getenv("ENV") == "DEV" {
		uid = r.URL.Query().Get("uid")
		if uid == "" {
			http.Error(w, "missing uid query parameter", http.StatusBadRequest)
			return
		}
	} else {
		// Production: verify Firebase token
		token := r.URL.Query().Get("token")
		if token == "" {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}

		if data.App != nil {
			authClient, err := data.App.Auth(r.Context())
			if err != nil {
				http.Error(w, "auth error", http.StatusInternalServerError)
				return
			}
			decoded, err := authClient.VerifyIDToken(r.Context(), token)
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
			uid = decoded.UID
		} else {
			http.Error(w, "firebase not initialized", http.StatusInternalServerError)
			return
		}
	}

	// Ensure user exists in MongoDB
	user, _ := data.FindOrCreateUser(r.Context(), uid, "", "")

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[WS] Upgrade error: %v", err)
		return
	}

	username := "Player"
	if user != nil && user.Username != "" {
		username = user.Username
	}

	client := &models.Client{
		ID:       uid,
		Username: username,
		Conn:     conn,
		Send:     make(chan []byte, 256),
	}

	GlobalConnectionHub.Register <- client

	wsClient := &WSClient{Client: client}
	go wsClient.WritePump()
	go wsClient.ReadPump()

	log.Printf("[WS] Client connected: %s", uid)
}
