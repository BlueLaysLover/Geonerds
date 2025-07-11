package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sharmaurvik/Flags-Guesser.git/internal/ws"
)

func main() {
	http.HandleFunc("/match" , ws.HandleWebSocket)

	port := ":8080"

	go ws.Hub.Run()
	fmt.Println("Server listening on", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal("Server error:", err)
	}
}


