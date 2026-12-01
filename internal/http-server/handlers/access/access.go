package access

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	middleware "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/middleware/auth"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage/postgres"
	"github.com/go-chi/chi"
	"github.com/jackc/pgx/v5/pgconn"
)

type Store interface {
	RoomAccess(context.Context, string) (bool, []string, error)
	SetRoomRestricted(context.Context, string, bool) error
	SetRoomGrant(context.Context, string, string, bool) error
	PayBooking(context.Context, string, string, string, string) (postgres.PaymentResult, error)
	IssueQR(context.Context, string, string) (string, error)
	VerifyQR(context.Context, string, bool) (string, string, error)
}

func List(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !admin(w, r) {
			return
		}
		roomID := chi.URLParam(r, "roomid")
		restricted, users, err := s.RoomAccess(r.Context(), roomID)
		if err != nil {
			fail(w, err)
			return
		}
		send(w, http.StatusOK, map[string]any{"roomId": roomID, "restricted": restricted, "userIds": users})
	}
}

func fail(w http.ResponseWriter, err error) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
		api.ErrorJSON(w, api.CodeInvalidRequest, "invalid id", http.StatusBadRequest)
		return
	}
	switch {
	case errors.Is(err, storage.ErrRoomNotExists), errors.Is(err, storage.ErrBookingNotExists), errors.Is(err, storage.ErrInvalidQR):
		api.ErrorJSON(w, api.CodeNotFound, "not found", http.StatusNotFound)
	case errors.Is(err, storage.ErrForbidden):
		api.ErrorJSON(w, api.CodeForbidden, "access denied", http.StatusForbidden)
	case errors.Is(err, storage.ErrAccessOutsideWindow):
		api.ErrorJSON(w, api.CodeForbidden, "QR действует с 10 минут до начала встречи до окончания слота", http.StatusForbidden)
	case errors.Is(err, storage.ErrPaymentConflict), errors.Is(err, storage.ErrInvalidPayment), errors.Is(err, storage.ErrPaymentExpired):
		api.ErrorJSON(w, api.CodeInvalidRequest, err.Error(), http.StatusConflict)
	default:
		api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
	}
}

func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func admin(w http.ResponseWriter, r *http.Request) bool {
	claims, ok := middleware.FromContext(r.Context())
	if !ok || claims.Role != "admin" {
		api.ErrorJSON(w, api.CodeForbidden, "admin role required", http.StatusForbidden)
		return false
	}
	return true
}

func user(w http.ResponseWriter, r *http.Request) (string, bool) {
	claims, ok := middleware.FromContext(r.Context())
	if !ok || claims.Role != "user" {
		api.ErrorJSON(w, api.CodeForbidden, "user role required", http.StatusForbidden)
		return "", false
	}
	return claims.UID, true
}

func Policy(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !admin(w, r) {
			return
		}
		var body struct {
			Restricted *bool `json:"restricted"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.Restricted == nil {
			api.ErrorJSON(w, api.CodeInvalidRequest, "restricted must be boolean", http.StatusBadRequest)
			return
		}
		roomID := chi.URLParam(r, "roomid")
		if err := s.SetRoomRestricted(r.Context(), roomID, *body.Restricted); err != nil {
			fail(w, err)
			return
		}
		send(w, http.StatusOK, map[string]any{"roomId": roomID, "restricted": *body.Restricted})
	}
}

func Grant(s Store, granted bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !admin(w, r) {
			return
		}
		roomID, userID := chi.URLParam(r, "roomid"), chi.URLParam(r, "userId")
		if err := s.SetRoomGrant(r.Context(), roomID, userID, granted); err != nil {
			fail(w, err)
			return
		}
		send(w, http.StatusOK, map[string]any{"roomId": roomID, "userId": userID, "granted": granted})
	}
}

func Pay(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := user(w, r)
		if !ok {
			return
		}
		key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
		if key == "" || len(key) > 128 {
			api.ErrorJSON(w, api.CodeInvalidRequest, "Idempotency-Key required", http.StatusBadRequest)
			return
		}
		var body struct {
			Outcome string `json:"outcome"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || (body.Outcome != "success" && body.Outcome != "fail") {
			api.ErrorJSON(w, api.CodeInvalidRequest, "outcome must be success or fail", http.StatusBadRequest)
			return
		}
		payment, err := s.PayBooking(r.Context(), chi.URLParam(r, "bookingId"), uid, key, body.Outcome)
		if err != nil {
			fail(w, err)
			return
		}
		send(w, http.StatusOK, map[string]any{"payment": payment})
	}
}

func QR(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := user(w, r)
		if !ok {
			return
		}
		token, err := s.IssueQR(r.Context(), chi.URLParam(r, "bookingId"), uid)
		if err != nil {
			fail(w, err)
			return
		}
		send(w, http.StatusOK, map[string]string{"qrPayload": token})
	}
}

func Verify(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !admin(w, r) {
			return
		}
		var body struct {
			QRPayload       string `json:"qrPayload"`
			SimulateArrival bool   `json:"simulateArrival"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.QRPayload == "" || len(body.QRPayload) > 128 {
			api.ErrorJSON(w, api.CodeInvalidRequest, "invalid qrPayload", http.StatusBadRequest)
			return
		}
		bookingID, roomID, err := s.VerifyQR(r.Context(), body.QRPayload, body.SimulateArrival)
		if err != nil {
			fail(w, err)
			return
		}
		send(w, http.StatusOK, map[string]any{"allowed": true, "bookingId": bookingID, "roomId": roomID, "simulated": body.SimulateArrival})
	}
}
