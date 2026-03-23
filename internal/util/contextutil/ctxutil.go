package contextutil

import "context"

type contextKey string

const (
	tokenString contextKey = "token"
	userID      contextKey = "userID"
	userRole    contextKey = "userRole"
)

func TokenFromContext(ctx context.Context) (string, bool) {
	tkn, ok := ctx.Value(tokenString).(string)
	return tkn, ok
}

func InsertInContextToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tokenString, token)
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	tkn, ok := ctx.Value(userID).(string)
	return tkn, ok
}

func UserRoleFromContext(ctx context.Context) (string, bool) {
	tkn, ok := ctx.Value(userRole).(string)
	return tkn, ok
}

func InsertInContextUser(ctx context.Context, userID string, role string) context.Context {
	ctx = context.WithValue(ctx, userID, userID)
	ctx = context.WithValue(ctx, userRole, role)
	return ctx
}
