package contextutil

import "context"

type contextKey string
type TxContextKey struct{}

const (
	tokenStringKey contextKey = "token"
	userIDKey      contextKey = "userID"
	userRoleKey    contextKey = "userRole"
)

func TokenFromContext(ctx context.Context) (string, bool) {
	tkn, ok := ctx.Value(tokenStringKey).(string)
	return tkn, ok
}

func InsertInContextToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tokenStringKey, token)
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	tkn, ok := ctx.Value(userIDKey).(string)
	return tkn, ok
}

func UserRoleFromContext(ctx context.Context) (string, bool) {
	tkn, ok := ctx.Value(userRoleKey).(string)
	return tkn, ok
}

func InsertInContextUser(ctx context.Context, userID string, role string) context.Context {
	ctx = context.WithValue(ctx, userIDKey, userID)
	ctx = context.WithValue(ctx, userRoleKey, role)
	return ctx
}
