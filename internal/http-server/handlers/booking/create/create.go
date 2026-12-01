package bookingcreate

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/domain/model"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers"
	middleware "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/middleware/auth"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/tracer"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/service"
	"github.com/go-playground/validator"
)

type Request struct {
	SlotID string `json:"slotId" validate:"required"`
}

type Response struct {
	Booking model.Booking `json:"booking"`
}

type BookingService interface {
	CreateBooking(
		ctx context.Context,
		slotId,
		userId string,
	) (id string, createdAt time.Time, err error)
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
			api.ErrorJSON(w, api.CodeForbidden, "only for user role", http.StatusForbidden)
			return
		}

		request := Request{}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			_, line, fname := tracer.Trace()
			log.Error("failed to decode request", "func", fname, "line", line, "err", err)
			api.ErrorJSON(w, api.CodeInvalidRequest, "invalid request", http.StatusBadRequest)
			return
		}

		validate := validator.New()
		err := validate.Struct(request)
		if err != nil {
			api.ErrorJSON(w, api.CodeInvalidRequest, "invalid request", http.StatusBadRequest)
			return
		}

		id, createdAt, err := bookingService.CreateBooking(
			r.Context(),
			request.SlotID,
			claims.UID,
		)
		if err != nil {
			if errors.Is(err, service.ErrInvalidSlot) {
				api.ErrorJSON(w, api.CodeSlotNotFound, "slot not found", http.StatusNotFound)
				return
			} else if errors.Is(err, service.ErrBusySlot) {
				api.ErrorJSON(w, api.CodeSlotAlreadyBooked, "slot already booked", http.StatusConflict)
				return
			} else if errors.Is(err, service.ErrForbidden) {
				api.ErrorJSON(w, api.CodeForbidden, "room access denied", http.StatusForbidden)
				return
			} else if errors.Is(err, service.ErrPastSlot) {
				api.ErrorJSON(w, api.CodeInvalidRequest, "slot is in the past", http.StatusBadRequest)
				return
			}
			api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		expiresAt := createdAt.Add(15 * time.Minute).UTC().Format(time.RFC3339)
		json.NewEncoder(w).Encode(Response{
			Booking: model.Booking{
				ID:               id,
				SlotID:           request.SlotID,
				UserID:           claims.UID,
				CreatedAt:        createdAt.UTC().Format(time.RFC3339),
				Status:           "pending_payment",
				PaymentExpiresAt: &expiresAt,
			},
		})
	}
}
