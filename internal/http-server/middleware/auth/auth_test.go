package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	middleware "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/middleware/auth"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/jwt"
	"github.com/stretchr/testify/require"
)

type mockJWTManager struct {
	VerifyTokenFunc func(token string) (*jwt.Claims, error)
}

func (m *mockJWTManager) VerifyToken(token string) (*jwt.Claims, error) {
	return m.VerifyTokenFunc(token)
}

func TestAuthMiddleware_NoHeader(t *testing.T) {
	manager := &mockJWTManager{}

	mw := middleware.AuthMiddleware(manager)

	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	handler := mw(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.False(t, nextCalled)
}

func TestAuthMiddleware_InvalidHeaderFormat(t *testing.T) {
	manager := &mockJWTManager{}

	mw := middleware.AuthMiddleware(manager)

	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	handler := mw(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "InvalidTokenFormat")

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.False(t, nextCalled)
}
