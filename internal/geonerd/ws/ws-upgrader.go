package ws

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/sharmaurvik/Flags-Guesser.git/data"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)

func getAllowedOrigins() map[string]bool {
	origins := map[string]bool{
		"http://localhost:3000":       true,
		"http://localhost:8080":       true,
		"https://geonerds.vercel.app": true,
	}
	extra := os.Getenv("ALLOWED_ORIGINS")
	if extra != "" {
		for _, o := range strings.Split(extra, ",") {
			o = strings.TrimSpace(o)
			if o != "" {
				origins[o] = true
			}
		}
	}
	return origins
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		if os.Getenv("ENV") == "DEV" {
			return true
		}
		origin := r.Header.Get("Origin")
		return getAllowedOrigins()[origin]
	},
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
