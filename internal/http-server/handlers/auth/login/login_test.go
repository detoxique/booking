package login_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/auth/login"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/service"
	"github.com/stretchr/testify/require"
)

type mockUserService struct {
	LoginFunc func(ctx context.Context, email, password string) (string, error)
}

func (m *mockUserService) Login(ctx context.Context, email, password string) (string, error) {
	return m.LoginFunc(ctx, email, password)
}

func TestLogin_InvalidJSON(t *testing.T) {
	logger := slog.Default()

	mockSvc := &mockUserService{}

	h := login.New(logger, mockSvc)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString("{bad json"))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestLogin_ValidationError(t *testing.T) {
	logger := slog.Default()

	mockSvc := &mockUserService{}

	h := login.New(logger, mockSvc)

	body := map[string]string{
		"email":    "not-an-email",
		"password": "",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestLogin_InvalidCredentials(t *testing.T) {
	logger := slog.Default()

	mockSvc := &mockUserService{
		LoginFunc: func(ctx context.Context, email, password string) (string, error) {
			return "", service.ErrInvalidCredentials
		},
	}

	h := login.New(logger, mockSvc)

	body := map[string]string{
		"email":    "test@example.com",
		"password": "wrong",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestLogin_InternalError(t *testing.T) {
	logger := slog.Default()

	mockSvc := &mockUserService{
		LoginFunc: func(ctx context.Context, email, password string) (string, error) {
			return "", errors.New("db down")
		},
	}

	h := login.New(logger, mockSvc)

	body := map[string]string{
		"email":    "test@example.com",
		"password": "123456",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestLogin_Success(t *testing.T) {
	logger := slog.Default()

	mockSvc := &mockUserService{
		LoginFunc: func(ctx context.Context, email, password string) (string, error) {
			require.Equal(t, "test@example.com", email)
			require.Equal(t, "123456", password)
			return "test-token", nil
		},
	}

	h := login.New(logger, mockSvc)

	body := map[string]string{
		"email":    "test@example.com",
		"password": "123456",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var resp login.Response
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	require.Equal(t, "test-token", resp.Token)
}
