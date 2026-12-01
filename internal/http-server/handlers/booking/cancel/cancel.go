package cancelbooking

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/domain/model"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers"
	middleware "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/middleware/auth"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/tracer"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/service"
	"github.com/go-chi/chi"
)

type Response struct {
	Booking model.Booking `yaml:"booking"`
}

type BookingService interface {
	Cancel(
		ctx context.Context,
		bookingID,
		userID string,
	) (*model.Booking, error)
}

func New(log *slog.Logger, bookingService BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := middleware.FromContext(r.Context())
		if !ok {
			api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
			return
		}

		// user only
		if claims.Role != handlers.UserRole {
			api.ErrorJSON(w, api.CodeForbidden, "for user role only", http.StatusForbidden)
			return
		}

		bookingID := chi.URLParam(r, "bookingId")

		booking, err := bookingService.Cancel(r.Context(), bookingID, claims.UID)
		if err != nil {
			_, line, fname := tracer.Trace()

			if errors.Is(err, service.ErrInvalidBooking) {
				api.ErrorJSON(w, api.CodeNotFound, "booking not found", http.StatusNotFound)
				return
			} else if errors.Is(err, service.ErrUserNotOwnBooking) {
				api.ErrorJSON(w, api.CodeForbidden, service.ErrUserNotOwnBooking.Error(), http.StatusForbidden)
				return
			}

			log.Error("failed to create room", "func", fname, "line", line, "err", err)
			api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Response{
			Booking: model.Booking{
				ID:           bookingID,
				SlotID:       booking.SlotID,
				UserID:       claims.UID,
				CreatedAt:    booking.CreatedAt,
				Status:       booking.Status,
				RoomID:       booking.RoomID,
				StartsAt:     booking.StartsAt,
				EndsAt:       booking.EndsAt,
				PriceKopecks: booking.PriceKopecks,
			},
		})
	}
}
