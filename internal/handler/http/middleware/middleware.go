package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/jwt"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/contextutil"
	"github.com/avito-internships/test-backend-1-LeoUraltsev/internal/util/httputil"
)

type AuthMiddleware struct {
	jwt *jwt.Token
}

func NewAuthMiddleware(j *jwt.Token) *AuthMiddleware {
	return &AuthMiddleware{
		jwt: j,
	}
}

func (a *AuthMiddleware) Auth(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bearerToken := r.Header.Get("Authorization")
		slog.Info("bearer token", bearerToken)
		if bearerToken == "" {
			httputil.RenderError(w, http.StatusUnauthorized, httputil.ErrInvalidRequest)
			return
		}
		tokenString := strings.Replace(bearerToken, "Bearer ", "", 1)
		if tokenString == "" {
			httputil.RenderError(w, http.StatusUnauthorized, httputil.ErrInvalidRequest)
			return
		}

		err := a.jwt.Validate(tokenString)
		if err != nil {
			httputil.RenderError(w, http.StatusUnauthorized, httputil.ErrInvalidRequest)
			return
		}
		ctx := contextutil.InsertInContextToken(r.Context(), tokenString)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
