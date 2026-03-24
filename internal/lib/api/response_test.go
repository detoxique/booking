package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
	"github.com/stretchr/testify/require"
)

func TestErrorJSON(t *testing.T) {
	rec := httptest.NewRecorder()

	code := "invalid_request"
	message := "bad input"
	status := http.StatusBadRequest

	api.ErrorJSON(rec, code, message, status)

	require.Equal(t, status, rec.Code)

	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var resp api.ErrorResponse
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)

	require.Equal(t, code, resp.Error.Code)
	require.Equal(t, message, resp.Error.Message)
}

func TestErrorJSON_RawBody(t *testing.T) {
	rec := httptest.NewRecorder()

	api.ErrorJSON(rec, "code", "msg", http.StatusUnauthorized)

	expected := `{"error":{"code":"code","message":"msg"}}` + "\n"

	require.Equal(t, expected, rec.Body.String())
}
