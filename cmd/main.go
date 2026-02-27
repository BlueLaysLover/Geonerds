package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/geonerd"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/geonerd/ws"
)

// entry point , hub chala , matchmaker chala  , get that log
func main() {

	// init database connection ?
	data.ConnectDB()

	// init firebase connection
	data.InitFirebase()

	// init redis db
	data.InitRedis()

	//Initializing all the hubs and matchmakers

	ws.GlobalConnectionHub = ws.NewConnectionHub()
	go ws.GlobalConnectionHub.Run()

	var EngineConfig = geonerd.DefaultEngineConfig()
	var GameEngine = geonerd.NewEngine(data.Rdb, EngineConfig)

	ws.GlobalRoomManager = geonerd.NewRoomManager(GameEngine)

	ws.GlobalMatchmakerHub = ws.NewMatchmakerHub(GameEngine)
	go ws.GlobalMatchmakerHub.Run()

	// Serve the new competitive UI at the root.
	competitiveUI := http.FileServer(http.Dir("../frontend/geonerd-competitive"))
	http.Handle("/", competitiveUI)

	// Keep the legacy auth screen available at /home.
	fs := http.FileServer(http.Dir("../frontend/public"))
	http.Handle("/home/", http.StripPrefix("/home", fs))

	http.HandleFunc("/match", ws.HandleWebSocket)
	// this handle websocket , upgrades the request 101
	// and client is added into Register channel Hub.register
	// writepump and readpump is initialized in the handler as well

	port := ":8080"

	fmt.Println("Server listening on", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Server error:", err)
	}
}
