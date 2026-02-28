package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
)

// ActiveRoomInfo is the public representation of an active room.
type ActiveRoomInfo struct {
	RoomID      string `json:"room_id"`
	RoomCode    string `json:"room_code"`
	ModeID      string `json:"mode_id"`
	RoomType    string `json:"room_type"`
	Phase       string `json:"phase"`
	PlayerCount int    `json:"player_count"`
	MaxPlayers  int    `json:"max_players"`
	IsPublic    bool   `json:"is_public"`
}

// GetActiveRoomsFunc is set by main.go to provide room data without circular imports.
var GetActiveRoomsFunc func() []ActiveRoomInfo

// RegisterRoutes sets up all REST API endpoints.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/profile", corsMiddleware(handleProfile))
	mux.HandleFunc("/api/leaderboard", corsMiddleware(handleLeaderboard))
	mux.HandleFunc("/api/history", corsMiddleware(handleHistory))
	mux.HandleFunc("/api/modes", corsMiddleware(handleModes))
	mux.HandleFunc("/api/check-username", corsMiddleware(handleCheckUsername))
	mux.HandleFunc("/api/set-username", corsMiddleware(handleSetUsername))
	mux.HandleFunc("/api/rooms", corsMiddleware(handleListRooms))
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// extractUID gets the user ID from query params (dev) or token (prod).
func extractUID(r *http.Request) (string, error) {
	if os.Getenv("ENV") == "DEV" {
		uid := r.URL.Query().Get("uid")
		if uid != "" {
			return uid, nil
		}
	}
	// For now, also support uid query param in prod for simplicity
	uid := r.URL.Query().Get("uid")
	if uid != "" {
		return uid, nil
	}
	return "", http.ErrNoCookie
}

func handleProfile(w http.ResponseWriter, r *http.Request) {
	uid, err := extractUID(r)
	if err != nil || uid == "" {
		http.Error(w, "uid required", http.StatusBadRequest)
		return
	}

	email := r.URL.Query().Get("email")
	username := r.URL.Query().Get("username")

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, err := data.FindOrCreateUser(ctx, uid, username, email)
	if err != nil {
		log.Printf("[API] profile error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func handleLeaderboard(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit := int64(50)
	if limitStr != "" {
		if parsed, err := strconv.ParseInt(limitStr, 10, 64); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	if limit > 100 {
		limit = 100
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	rows, err := data.GetLeaderboard(ctx, limit)
	if err != nil {
		log.Printf("[API] leaderboard error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if rows == nil {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"leaderboard": []interface{}{},
		})
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"leaderboard": rows,
	})
}

func handleHistory(w http.ResponseWriter, r *http.Request) {
	uid, err := extractUID(r)
	if err != nil || uid == "" {
		http.Error(w, "uid required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	matches, err := data.GetMatchHistory(ctx, uid, 20)
	if err != nil {
		log.Printf("[API] history error: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Collect all unique opponent UIDs and resolve them to usernames
	uidSet := make(map[string]struct{})
	for _, m := range matches {
		uidSet[m.Player1UID] = struct{}{}
		uidSet[m.Player2UID] = struct{}{}
	}
	uids := make([]string, 0, len(uidSet))
	for u := range uidSet {
		uids = append(uids, u)
	}
	names, _ := data.GetUsernamesByUIDs(ctx, uids)
	if names == nil {
		names = make(map[string]string)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"matches": matches,
		"names":   names,
	})
}

func handleModes(w http.ResponseWriter, r *http.Request) {
	modes := []map[string]string{
		{"id": "flag", "name": "Identify Country by Flag", "icon": "🏳️"},
		{"id": "capital", "name": "Identify Capital", "icon": "🏛️"},
		{"id": "map", "name": "Identify Country by Map", "icon": "🗺️"},
		{"id": "competitive", "name": "Competitive 1v1", "icon": "⚔️"},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"modes": modes,
	})
}

func handleCheckUsername(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	if username == "" {
		http.Error(w, "username required", http.StatusBadRequest)
		return
	}
	if len(username) < 3 || len(username) > 20 {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"available": false, "reason": "Username must be 3-20 characters"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	available, err := data.CheckUsernameAvailable(ctx, username)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"available": available})
}

func handleSetUsername(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}

	var body struct {
		UID      string `json:"uid"`
		Username string `json:"username"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.UID == "" || body.Username == "" {
		http.Error(w, "uid and username required", http.StatusBadRequest)
		return
	}
	if len(body.Username) < 3 || len(body.Username) > 20 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"error": "Username must be 3-20 characters"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	available, err := data.CheckUsernameAvailable(ctx, body.Username)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if !available {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]interface{}{"error": "Username already taken"})
		return
	}

	if err := data.SetUsername(ctx, body.UID, body.Username); err != nil {
		log.Printf("[API] set-username error: %v", err)
		http.Error(w, "failed to set username", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"ok": true})
}

// handleListRooms returns currently active PUBLIC rooms for the rooms browser.
func handleListRooms(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var rooms []ActiveRoomInfo
	if GetActiveRoomsFunc != nil {
		allRooms := GetActiveRoomsFunc()
		for _, room := range allRooms {
			if room.IsPublic {
				rooms = append(rooms, room)
			}
		}
	}
	if rooms == nil {
		rooms = []ActiveRoomInfo{}
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"rooms": rooms,
	})
}
