package data

import (
	"context"
	"log"

	"os"

	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

var App *firebase.App

func InitFirebase() {
	// Check for GOOGLE_APPLICATION_CREDENTIALS env var first (production),
	// then fall back to local file paths (dev).
	credPath := os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")
	if credPath == "" {
		// Try common local paths
		for _, p := range []string{"serviceaccount.json", "../serviceaccount.json"} {
			if _, err := os.Stat(p); err == nil {
				credPath = p
				break
			}
		}
	}
	if credPath == "" {
		log.Println("Firebase: no credentials found, skipping init")
		return
	}

	opt := option.WithCredentialsFile(credPath)

	var err error
	App, err = firebase.NewApp(context.Background(), nil, opt)

	if err != nil {
		log.Fatal("error initialising firebase admin sdk ", err)
	} else {
		log.Println("Firebase initialized")
	}
}
