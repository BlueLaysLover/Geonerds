package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
)

// usernameRegex allows only alphanumeric, underscores, and hyphens.
var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// ---------------------------------------------------------------------------
// Simple in-memory rate limiter for REST API endpoints
// ---------------------------------------------------------------------------

type ipRateLimiter struct {
	mu       sync.Mutex
	requests map[string][]time.Time
}

var apiLimiter = &ipRateLimiter{requests: make(map[string][]time.Time)}

// allow checks if the given key (IP or IP+path) is within the rate limit.
// Returns false if the limit has been exceeded.
func (l *ipRateLimiter) allow(key string, maxRequests int, window time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-window)

	// Prune old entries
	entries := l.requests[key]
	valid := entries[:0]
	for _, t := range entries {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}

	if len(valid) >= maxRequests {
		l.requests[key] = valid
		return false
	}

	l.requests[key] = append(valid, now)
	return true
}

// rateLimitMiddleware wraps a handler with per-IP rate limiting.
func rateLimitMiddleware(maxRequests int, window time.Duration, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		// Use X-Forwarded-For if behind a proxy
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			ip = strings.Split(forwarded, ",")[0]
		}
		key := ip + ":" + r.URL.Path

		if !apiLimiter.allow(key, maxRequests, window) {
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		next(w, r)
	}
}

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
	mux.HandleFunc("/api/profile", corsMiddleware(rateLimitMiddleware(30, time.Minute, handleProfile)))
	mux.HandleFunc("/api/leaderboard", corsMiddleware(rateLimitMiddleware(30, time.Minute, handleLeaderboard)))
	mux.HandleFunc("/api/history", corsMiddleware(rateLimitMiddleware(30, time.Minute, handleHistory)))
	mux.HandleFunc("/api/modes", corsMiddleware(rateLimitMiddleware(60, time.Minute, handleModes)))
	mux.HandleFunc("/api/check-username", corsMiddleware(rateLimitMiddleware(20, time.Minute, handleCheckUsername)))
	mux.HandleFunc("/api/set-username", corsMiddleware(rateLimitMiddleware(5, time.Minute, handleSetUsername)))
	mux.HandleFunc("/api/rooms", corsMiddleware(rateLimitMiddleware(30, time.Minute, handleListRooms)))
}

// getAllowedOrigins returns the set of permitted CORS origins.
// Set ALLOWED_ORIGINS env var as comma-separated list for production.
// e.g. ALLOWED_ORIGINS=https://geonerds.vercel.app,https://www.geonerds.com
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

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if os.Getenv("ENV") == "DEV" {
			// In dev mode, allow all origins for convenience
			w.Header().Set("Access-Control-Allow-Origin", origin)
		} else if getAllowedOrigins()[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}

// extractUID gets the user ID from query params (dev) or Firebase token (prod).
func extractUID(r *http.Request) (string, error) {
	if os.Getenv("ENV") == "DEV" {
		// DEV mode: accept uid query param for convenience
		uid := r.URL.Query().Get("uid")
		if uid != "" {
			return uid, nil
		}
	}

	// Production: require Firebase Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("authorization required")
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	tokenString = strings.TrimSpace(tokenString)
	if tokenString == "" {
		return "", errors.New("invalid authorization header")
	}

	if data.App == nil {
		return "", errors.New("firebase not initialized")
	}
	client, err := data.App.Auth(r.Context())
	if err != nil {
		return "", fmt.Errorf("auth client error: %w", err)
	}
	token, err := client.VerifyIDToken(r.Context(), tokenString)
	if err != nil {
		return "", fmt.Errorf("invalid token: %w", err)
	}
	return token.UID, nil
}

func handleProfile(w http.ResponseWriter, r *http.Request) {
	uid, err := extractUID(r)
	if err != nil || uid == "" {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Only pass email/username for user creation if this is a first-time authenticated call.
	// In production, these come from the Firebase token, not query params.
	email := ""
	username := ""
	if os.Getenv("ENV") == "DEV" {
		email = r.URL.Query().Get("email")
		username = r.URL.Query().Get("username")
	}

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
		http.Error(w, "authentication required", http.StatusUnauthorized)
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
	if !usernameRegex.MatchString(username) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"available": false, "reason": "Username can only contain letters, numbers, underscores, and hyphens"})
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

	// Authenticate: the caller must prove they own this UID
	callerUID, err := extractUID(r)
	if err != nil || callerUID == "" {
		http.Error(w, "authentication required", http.StatusUnauthorized)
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

	// Ensure the authenticated user can only set their own username
	if callerUID != body.UID {
		http.Error(w, "cannot set username for another user", http.StatusForbidden)
		return
	}

	if len(body.Username) < 3 || len(body.Username) > 20 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"error": "Username must be 3-20 characters"})
		return
	}
	if !usernameRegex.MatchString(body.Username) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{"error": "Username can only contain letters, numbers, underscores, and hyphens"})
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
