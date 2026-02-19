package middleware

import "context"

// contextKey prevents collisions with other context values.
type contextKey string

const (
	// ContextUIDKey stores the Firebase UID string.
	ContextUIDKey contextKey = "uid"
	// ContextEmailKey stores the Firebase user email.
	ContextEmailKey contextKey = "user_email"
)

// UIDFromContext extracts the UID from context.
func UIDFromContext(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(ContextUIDKey).(string)
	return value, ok
}

// EmailFromContext extracts the email from context.
func EmailFromContext(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(ContextEmailKey).(string)
	return value, ok
}
