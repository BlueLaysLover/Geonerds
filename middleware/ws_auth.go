package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
)

// ExtractTokenFromRequest pulls a Firebase ID token from headers or query params.
//
// WebSocket clients can supply the token in either:
// - Authorization: Bearer <token>
// - ?token=<token> query parameter
func ExtractTokenFromRequest(r *http.Request) string {
	// Try Authorization header first.
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		return strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	}

	// Fallback to query param for WebSocket clients.
	return strings.TrimSpace(r.URL.Query().Get("token"))
}

// VerifyFirebaseToken verifies a Firebase ID token and returns uid + claims.
func VerifyFirebaseToken(ctx context.Context, tokenString string) (string, map[string]interface{}, error) {
	if tokenString == "" {
		return "", nil, errors.New("missing token")
	}
	if data.App == nil {
		return "", nil, errors.New("firebase not initialized")
	}

	client, err := data.App.Auth(ctx)
	if err != nil {
		return "", nil, err
	}

	token, err := client.VerifyIDToken(ctx, tokenString)
	if err != nil {
		return "", nil, err
	}

	return token.UID, token.Claims, nil
}
