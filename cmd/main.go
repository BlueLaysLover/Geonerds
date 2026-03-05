package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/api"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/geonerd"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/geonerd/ws"
)

func main() {
	// Load environment
	_ = os.Setenv("ENV", "DEV") // default for local dev

	// Initialize databases
	data.ConnectDB()
	data.InitRedis()

	// Ensure MongoDB indexes
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := data.EnsureIndexes(ctx); err != nil {
		log.Printf("Warning: MongoDB index creation: %v", err)
	}

	// Initialize Firebase (optional, skip if service account not found)
	if _, err := os.Stat("../serviceaccount.json"); err == nil {
		data.InitFirebase()
	} else {
		log.Println("Firebase service account not found, skipping Firebase init")
	}

	// Initialize game engine
	engineConfig := geonerd.DefaultEngineConfig()
	gameEngine := geonerd.NewEngine(data.Rdb, engineConfig)

	// Initialize WebSocket infrastructure
	ws.GlobalConnectionHub = ws.NewConnectionHub()
	go ws.GlobalConnectionHub.Run()

	ws.GlobalRoomManager = geonerd.NewRoomManager(gameEngine)

	ws.GlobalMatchmakerHub = ws.NewMatchmakerHub(gameEngine)
	go ws.GlobalMatchmakerHub.Run()

	// Background worker: clean up expired rooms and finalize competitive games
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			bgCtx := context.Background()
			closed, _ := ws.GlobalRoomManager.HandleDueRoomsWithGameOver(bgCtx, 50)
			if len(closed) > 0 {
				log.Printf("[Worker] Closed %d expired rooms", len(closed))
			}
		}
	}()

	// Set up HTTP routes
	mux := http.NewServeMux()

	// Wire the rooms list API callback (avoids circular import)
	api.GetActiveRoomsFunc = func() []api.ActiveRoomInfo {
		ctx := context.Background()
		entries := ws.GlobalRoomManager.GetActiveRoomsList(ctx)
		result := make([]api.ActiveRoomInfo, len(entries))
		for i, e := range entries {
			result[i] = api.ActiveRoomInfo{
				RoomID:      e.RoomID,
				RoomCode:    e.RoomCode,
				ModeID:      e.ModeID,
				RoomType:    e.RoomType,
				Phase:       e.Phase,
				PlayerCount: e.PlayerCount,
				MaxPlayers:  e.MaxPlayers,
				IsPublic:    e.IsPublic,
			}
		}
		return result
	}

	// REST API
	api.RegisterRoutes(mux)

	// WebSocket endpoint
	mux.HandleFunc("/ws", ws.HandleWebSocket)

	// Serve frontend (Next.js static export, or fallback)
	frontendDir := "../frontend/geonerds/out"
	if _, err := os.Stat(frontendDir); err == nil {
		fs := http.FileServer(http.Dir(frontendDir))
		mux.Handle("/", fs)
	} else {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprintf(w, `<h1>🌍 GeoNerd API Server</h1>
			<p>Backend running. Start the frontend separately:</p>
			<code>cd frontend/geonerds && npm run dev</code>
			<p>Then visit <a href="http://localhost:3000">http://localhost:3000</a></p>`)
		})
	}

	port := ":8080"
	fmt.Printf("🌍 GeoNerd server listening on %s\n", port)
	fmt.Println("   WebSocket: ws://localhost:8080/ws?uid=<uid>")
	fmt.Println("   API: http://localhost:8080/api/profile?uid=<uid>")
	fmt.Println("   API: http://localhost:8080/api/leaderboard")

	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatal("Server error:", err)
	}
}
