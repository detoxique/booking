package dummylogin_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/auth/dummylogin"
	"github.com/stretchr/testify/require"
)

type mockUserService struct {
	DummyLoginFunc func(ctx context.Context, role string) (string, error)
}

func (m *mockUserService) DummyLogin(ctx context.Context, role string) (string, error) {
	return m.DummyLoginFunc(ctx, role)
}

func TestHandler_Success(t *testing.T) {
	logger := slog.Default()

	mockSvc := &mockUserService{
		DummyLoginFunc: func(ctx context.Context, role string) (string, error) {
			require.Equal(t, "admin", role)
			return "test-token", nil
		},
	}

	h := dummylogin.New(logger, mockSvc)

	body := map[string]string{
		"role": "admin",
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/dummylogin", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var resp dummylogin.Response
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	require.Equal(t, "test-token", resp.Token)
}

func TestHandler_InvalidJSON(t *testing.T) {
	logger := slog.Default()

	mockSvc := &mockUserService{
		DummyLoginFunc: func(ctx context.Context, role string) (string, error) {
			return "", nil
		},
	}

	h := dummylogin.New(logger, mockSvc)

	req := httptest.NewRequest(http.MethodPost, "/dummylogin", bytes.NewBufferString("{invalid json"))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
}
