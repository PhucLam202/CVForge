package middleware

import (
	"context"

	"github.com/google/uuid"
)

type contextKey string

const userIDKey contextKey = "current_user_id"
const requestStateKey contextKey = "request_state"

type requestState struct {
	UserID  *uuid.UUID
	TraceID string
	LogID   *uuid.UUID
}

// WithUserID stores the authenticated user's ID in request context. Handlers
// can read it later without parsing the JWT again.
func WithUserID(ctx context.Context, userID uuid.UUID) context.Context {
	if state, ok := ctx.Value(requestStateKey).(*requestState); ok {
		state.UserID = &userID
		return ctx
	}
	return context.WithValue(ctx, userIDKey, userID)
}

// UserID returns the authenticated user's ID from context. The boolean is false
// when the route is public or the auth middleware was not applied.
func UserID(ctx context.Context) (uuid.UUID, bool) {
	if state, ok := ctx.Value(requestStateKey).(*requestState); ok && state.UserID != nil {
		return *state.UserID, true
	}
	userID, ok := ctx.Value(userIDKey).(uuid.UUID)
	return userID, ok
}

func withRequestState(ctx context.Context, state *requestState) context.Context {
	return context.WithValue(ctx, requestStateKey, state)
}

func requestStateFrom(ctx context.Context) (*requestState, bool) {
	state, ok := ctx.Value(requestStateKey).(*requestState)
	return state, ok
}
