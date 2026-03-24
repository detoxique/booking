package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/jwt"
)

type contextKeyJWT struct{}

var JWTContextKey = &contextKeyJWT{}

type JWTManager interface {
	VerifyToken(tokenStr string) (*jwt.Claims, error)
}

func AuthMiddleware(manager JWTManager) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				api.ErrorJSON(w, api.CodeUnauthorized, "unauthorized", http.StatusUnauthorized)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				api.ErrorJSON(w, api.CodeUnauthorized, "unauthorized", http.StatusUnauthorized)
				return
			}

			tokenStr := parts[1]
			claims, err := manager.VerifyToken(tokenStr)
			if err != nil {
				api.ErrorJSON(w, api.CodeUnauthorized, "unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), JWTContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func FromContext(ctx context.Context) (*jwt.Claims, bool) {
	claims, ok := ctx.Value(JWTContextKey).(*jwt.Claims)
	return claims, ok
}
