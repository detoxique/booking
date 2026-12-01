package saas

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	middleware "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/middleware/auth"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/jwt"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage/postgres"
	"github.com/go-chi/chi"
)

type Store interface {
	CreateCoworking(context.Context, string, string, string, string) (postgres.Coworking, error)
	MyCoworkings(context.Context, string) ([]postgres.Coworking, error)
	MembershipRole(context.Context, string, string) (string, error)
	Members(context.Context, string) ([]postgres.Member, error)
	CreateInvitation(context.Context, string, string, string) (postgres.Invitation, string, error)
	Invitations(context.Context, string) ([]postgres.Invitation, error)
	AcceptInvitation(context.Context, string, string) (string, error)
	SetRoomPrice(context.Context, string, int) error
	PaySubscription(context.Context, string, string, string, string, string) (postgres.SubscriptionPayment, error)
	SubscriptionPayments(context.Context, string) ([]postgres.SubscriptionPayment, error)
	Dashboard(context.Context, string) (postgres.Dashboard, error)
	Calendar(context.Context, string, time.Time) ([]postgres.CalendarSlot, error)
}

type roleKey struct{}

func role(ctx context.Context) string { value, _ := ctx.Value(roleKey{}).(string); return value }
func uid(ctx context.Context) string {
	claims, _ := middleware.FromContext(ctx)
	if claims == nil {
		return ""
	}
	return claims.UID
}
func org(r *http.Request) string { return chi.URLParam(r, "coworkingId") }

func reply(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, storage.ErrForbidden):
		api.ErrorJSON(w, api.CodeForbidden, "access denied", http.StatusForbidden)
	case errors.Is(err, storage.ErrPlanLimit):
		api.ErrorJSON(w, api.CodeForbidden, "plan limit reached", http.StatusForbidden)
	case errors.Is(err, storage.ErrRoomNotExists), errors.Is(err, storage.ErrInvalidQR):
		api.ErrorJSON(w, api.CodeNotFound, "not found", http.StatusNotFound)
	case errors.Is(err, storage.ErrInvalidPayment):
		api.ErrorJSON(w, api.CodeInvalidRequest, "invalid or expired invitation", http.StatusConflict)
	default:
		slog.Error("saas request failed", "err", err)
		api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
	}
}

func require(w http.ResponseWriter, r *http.Request, allowed ...string) bool {
	for _, value := range allowed {
		if role(r.Context()) == value {
			return true
		}
	}
	api.ErrorJSON(w, api.CodeForbidden, "insufficient role", http.StatusForbidden)
	return false
}

func Scope(s Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := middleware.FromContext(r.Context())
			if !ok {
				api.ErrorJSON(w, api.CodeUnauthorized, "unauthorized", http.StatusUnauthorized)
				return
			}
			coworkingID := org(r)
			memberRole, err := s.MembershipRole(r.Context(), coworkingID, claims.UID)
			if err != nil {
				fail(w, err)
				return
			}
			legacyRole := "user"
			if memberRole == "owner" || memberRole == "admin" {
				legacyRole = "admin"
			}
			ctx := postgres.WithCoworking(r.Context(), coworkingID)
			ctx = context.WithValue(ctx, roleKey{}, memberRole)
			ctx = context.WithValue(ctx, middleware.JWTContextKey, &jwt.Claims{UID: claims.UID, Role: legacyRole})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func LegacyScope(s Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := middleware.FromContext(r.Context())
			if !ok {
				api.ErrorJSON(w, api.CodeUnauthorized, "unauthorized", http.StatusUnauthorized)
				return
			}
			memberRole, err := s.MembershipRole(r.Context(), postgres.LegacyCoworkingID, claims.UID)
			if err != nil {
				fail(w, err)
				return
			}
			legacyRole := "user"
			if memberRole == "owner" || memberRole == "admin" {
				legacyRole = "admin"
			}
			ctx := postgres.WithCoworking(r.Context(), postgres.LegacyCoworkingID)
			ctx = context.WithValue(ctx, roleKey{}, memberRole)
			ctx = context.WithValue(ctx, middleware.JWTContextKey, &jwt.Claims{UID: claims.UID, Role: legacyRole})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func ListCoworkings(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := s.MyCoworkings(r.Context(), uid(r.Context()))
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, http.StatusOK, map[string]any{"coworkings": items})
	}
}

func CreateCoworking(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Address     string `json:"address"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || strings.TrimSpace(body.Name) == "" {
			api.ErrorJSON(w, api.CodeInvalidRequest, "name required", http.StatusBadRequest)
			return
		}
		item, err := s.CreateCoworking(r.Context(), uid(r.Context()), strings.TrimSpace(body.Name), body.Description, body.Address)
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, http.StatusCreated, map[string]any{"coworking": item})
	}
}

func Members(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !require(w, r, "owner", "admin") {
			return
		}
		items, err := s.Members(r.Context(), org(r))
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, http.StatusOK, map[string]any{"members": items})
	}
}

func Invitations(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !require(w, r, "owner", "admin") {
			return
		}
		items, err := s.Invitations(r.Context(), org(r))
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, http.StatusOK, map[string]any{"invitations": items})
	}
}

func Invite(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !require(w, r, "owner", "admin") {
			return
		}
		var body struct {
			Role string `json:"role"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || (body.Role != "admin" && body.Role != "member") || (body.Role == "admin" && role(r.Context()) != "owner") {
			api.ErrorJSON(w, api.CodeInvalidRequest, "invalid invitation role", http.StatusBadRequest)
			return
		}
		item, token, err := s.CreateInvitation(r.Context(), org(r), uid(r.Context()), body.Role)
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, http.StatusCreated, map[string]any{"invitation": item, "token": token})
	}
}

func Accept(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Token string `json:"token"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.Token == "" {
			api.ErrorJSON(w, api.CodeInvalidRequest, "token required", http.StatusBadRequest)
			return
		}
		id, err := s.AcceptInvitation(r.Context(), uid(r.Context()), body.Token)
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, http.StatusOK, map[string]string{"coworkingId": id})
	}
}

func Price(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !require(w, r, "owner", "admin") {
			return
		}
		var body struct {
			PriceKopecks int `json:"priceKopecks"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || body.PriceKopecks < 100 || body.PriceKopecks > 10000000 {
			api.ErrorJSON(w, api.CodeInvalidRequest, "invalid price", http.StatusBadRequest)
			return
		}
		if err := s.SetRoomPrice(r.Context(), chi.URLParam(r, "roomid"), body.PriceKopecks); err != nil {
			fail(w, err)
			return
		}
		reply(w, http.StatusOK, map[string]int{"priceKopecks": body.PriceKopecks})
	}
}

func PaySubscription(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !require(w, r, "owner") {
			return
		}
		key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
		var body struct {
			Plan    string `json:"plan"`
			Outcome string `json:"outcome"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || key == "" || len(key) > 128 || (body.Plan != "starter" && body.Plan != "pro") || (body.Outcome != "success" && body.Outcome != "fail") {
			api.ErrorJSON(w, api.CodeInvalidRequest, "invalid payment request", http.StatusBadRequest)
			return
		}
		item, err := s.PaySubscription(r.Context(), org(r), uid(r.Context()), key, body.Plan, body.Outcome)
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, http.StatusOK, map[string]any{"payment": item})
	}
}

func SubscriptionPayments(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !require(w, r, "owner") {
			return
		}
		items, err := s.SubscriptionPayments(r.Context(), org(r))
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, http.StatusOK, map[string]any{"payments": items})
	}
}

func Dashboard(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !require(w, r, "owner", "admin") {
			return
		}
		data, err := s.Dashboard(r.Context(), org(r))
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, http.StatusOK, map[string]any{"dashboard": data})
	}
}

func Calendar(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !require(w, r, "owner", "admin") {
			return
		}
		date, err := time.Parse("2006-01-02", r.URL.Query().Get("date"))
		if err != nil {
			api.ErrorJSON(w, api.CodeInvalidRequest, "invalid date", http.StatusBadRequest)
			return
		}
		items, err := s.Calendar(r.Context(), org(r), date)
		if err != nil {
			fail(w, err)
			return
		}
		reply(w, http.StatusOK, map[string]any{"slots": items})
	}
}
