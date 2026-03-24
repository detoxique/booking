package bookingslist

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/domain/model"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers"
	middleware "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/middleware/auth"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
)

type Response struct {
	Bookings   []*model.Booking `json:"bookings"`
	Pagination model.Pagination `json:"pagination"`
}

type BookingService interface {
	BookingsList(
		ctx context.Context,
		page,
		pageSize int,
	) (bookings []*model.Booking, total int, err error)
}

func New(log *slog.Logger, bookingService BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := middleware.FromContext(r.Context())
		if !ok {
			api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
			return
		}

		// admin only
		if claims.Role != handlers.AdminRole {
			api.ErrorJSON(w, api.CodeForbidden, "forbidden", http.StatusForbidden)
			return
		}

		page, pageSize, err := validateBookingListRequest(r)
		if err != nil {
			api.ErrorJSON(w, api.CodeInvalidRequest, err.Error(), http.StatusBadRequest)
			return
		}

		bookings, total, err := bookingService.BookingsList(r.Context(), page, pageSize)
		if err != nil {
			api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Response{
			Bookings: bookings,
			Pagination: model.Pagination{
				Page:     page,
				PageSize: pageSize,
				Total:    total,
			},
		})
	}
}

func validateBookingListRequest(r *http.Request) (page, pageSize int, err error) {
	page, err = strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		page = 1
	}

	if page < 1 {
		return 0, 0, fmt.Errorf("invalid page")
	}

	pageSize, err = strconv.Atoi(r.URL.Query().Get("pageSize"))
	if err != nil {
		pageSize = 20
	}

	if pageSize < 1 || pageSize > 100 {
		return 0, 0, fmt.Errorf("invalid page size")
	}

	return page, pageSize, nil
}
