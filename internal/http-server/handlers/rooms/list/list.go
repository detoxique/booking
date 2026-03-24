package roomslist

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/domain/model"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/tracer"
)

type Response struct {
	Rooms []*model.Room `json:"rooms"`
}

type BookingService interface {
	RoomsList(
		ctx context.Context,
	) ([]*model.Room, error)
}

func New(log *slog.Logger, bookingService BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _, fname := tracer.Trace()
		log = log.With(
			slog.String("func", fname),
		)

		rooms, err := bookingService.RoomsList(r.Context())
		if err != nil {
			_, line, fname := tracer.Trace()
			log.Error("failed to create room", "func", fname, "line", line, "err", err)
			api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Response{
			Rooms: rooms,
		})
	}
}
