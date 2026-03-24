package mybookings

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/domain/model"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers"
	middleware "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/middleware/auth"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
)

type Response struct {
	Bookings []*model.Booking `json:"bookings"`
}

type BookingService interface {
	MyBookings(
		ctx context.Context,
		userID string,
	) ([]*model.Booking, error)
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
			api.ErrorJSON(w, api.CodeForbidden, "forbidden", http.StatusForbidden)
			return
		}

		bookings, err := bookingService.MyBookings(r.Context(), claims.UID)
		if err != nil {
			api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Response{
			Bookings: bookings,
		})
	}
}
