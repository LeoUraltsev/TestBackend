package contextutil

import "context"

type contextKey string

const tokenString contextKey = "token"

func TokenFromContext(ctx context.Context) (string, bool) {
	tkn, ok := ctx.Value(tokenString).(string)
	return tkn, ok
}

func InsertInContextToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tokenString, token)
}
