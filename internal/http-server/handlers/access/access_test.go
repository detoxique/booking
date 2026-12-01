package access

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	middleware "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/middleware/auth"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/jwt"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage/postgres"
	"github.com/go-chi/chi"
)

type fakeStore struct {
	paid    bool
	granted bool
}

func (f *fakeStore) RoomAccess(context.Context, string) (bool, []string, error) {
	return true, []string{"user-id"}, nil
}

func (f *fakeStore) SetRoomRestricted(context.Context, string, bool) error { return nil }
func (f *fakeStore) SetRoomGrant(_ context.Context, _, _ string, granted bool) error {
	f.granted = granted
	return nil
}
func (f *fakeStore) PayBooking(_ context.Context, _, _, _, outcome string) (postgres.PaymentResult, error) {
	f.paid = true
	if outcome == "fail" {
		return postgres.PaymentResult{Status: "failed"}, nil
	}
	return postgres.PaymentResult{Status: "succeeded"}, nil
}
func (f *fakeStore) IssueQR(context.Context, string, string) (string, error) {
	if !f.paid {
		return "", storage.ErrInvalidPayment
	}
	return "sample-token", nil
}
func (f *fakeStore) VerifyQR(_ context.Context, token string, _ bool) (string, string, error) {
	if token != "sample-token" {
		return "", "", storage.ErrInvalidQR
	}
	return "booking-id", "room-id", nil
}

func request(method, path, body, role string) *http.Request {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Idempotency-Key", "test-key")
	ctx := context.WithValue(r.Context(), middleware.JWTContextKey, &jwt.Claims{UID: "user-id", Role: role})
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("bookingId", "booking-id")
	ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
	return r.WithContext(ctx)
}

func TestPayRequiresUserAndValidOutcome(t *testing.T) {
	f := &fakeStore{}
	for _, tc := range []struct {
		role, body string
		want       int
	}{
		{"admin", `{"outcome":"success"}`, http.StatusForbidden},
		{"user", `{"outcome":"unknown"}`, http.StatusBadRequest},
		{"user", `{"outcome":"success"}`, http.StatusOK},
	} {
		w := httptest.NewRecorder()
		Pay(f)(w, request("POST", "/bookings/booking-id/pay", tc.body, tc.role))
		if w.Code != tc.want {
			t.Fatalf("role %s body %s: got %d, want %d", tc.role, tc.body, w.Code, tc.want)
		}
	}
	if !f.paid {
		t.Fatal("payment was not passed to storage")
	}
}

func TestQRRequiresPaymentAndAdminVerification(t *testing.T) {
	f := &fakeStore{}
	w := httptest.NewRecorder()
	QR(f)(w, request("POST", "/bookings/booking-id/qr", "", "user"))
	if w.Code != http.StatusConflict {
		t.Fatalf("unpaid QR: got %d", w.Code)
	}
	f.paid = true
	w = httptest.NewRecorder()
	QR(f)(w, request("POST", "/bookings/booking-id/qr", "", "user"))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "sample-token") {
		t.Fatalf("paid QR: got %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	Verify(f)(w, request("POST", "/access/verify", `{"qrPayload":"sample-token"}`, "user"))
	if w.Code != http.StatusForbidden {
		t.Fatalf("user verification: got %d", w.Code)
	}
	w = httptest.NewRecorder()
	Verify(f)(w, request("POST", "/access/verify", `{"qrPayload":"sample-token"}`, "admin"))
	if w.Code != http.StatusOK {
		t.Fatalf("admin verification: got %d", w.Code)
	}
}

func TestRoomAccessListRequiresAdmin(t *testing.T) {
	f := &fakeStore{}
	w := httptest.NewRecorder()
	List(f)(w, request("GET", "/rooms/room-id/access", "", "user"))
	if w.Code != http.StatusForbidden {
		t.Fatalf("user list: got %d", w.Code)
	}
	w = httptest.NewRecorder()
	List(f)(w, request("GET", "/rooms/room-id/access", "", "admin"))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "user-id") {
		t.Fatalf("admin list: got %d %s", w.Code, w.Body.String())
	}
}
