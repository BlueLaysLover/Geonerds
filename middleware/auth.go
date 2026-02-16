package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
)

// AuthMiddleware verifies Firebase ID tokens and injects the uid into context.
//
// The client must send an Authorization header in the form:
//   Authorization: Bearer <firebase_id_token>
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if data.App == nil {
			log.Println("Firebase not initialized")
			http.Error(w, "firebase not initialized", http.StatusInternalServerError)
			return
		}

		authHeader := r.Header.Get("Authorization")
		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if tokenString == "" {
			http.Error(w, "missing auth token", http.StatusUnauthorized)
			return
		}

		ctx := context.Background()

		client, err := data.App.Auth(ctx)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		token, err := client.VerifyIDToken(ctx, tokenString)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		// Inject uid and email into request context for downstream handlers.
		reqCtx := context.WithValue(r.Context(), ContextUIDKey, token.UID)
		if email, ok := token.Claims["email"].(string); ok {
			reqCtx = context.WithValue(reqCtx, ContextEmailKey, email)
		}

		next.ServeHTTP(w, r.WithContext(reqCtx))
	})
}
