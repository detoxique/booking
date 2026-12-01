package create

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"errors"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/domain/model"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers"
	middleware "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/middleware/auth"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/tracer"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage"
	"github.com/go-playground/validator"
)

type Request struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity"`
}

type Response struct {
	Room model.Room `json:"room"`
}

type BookingService interface {
	CreateRoom(
		ctx context.Context,
		name,
		description string,
		capacity int,
	) (id string, createdAt time.Time, err error)
}

func New(log *slog.Logger, bookingService BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _, fname := tracer.Trace()
		log = log.With(
			slog.String("func", fname),
		)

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

		id, createdAt, err := bookingService.CreateRoom(
			r.Context(),
			request.Name,
			request.Description,
			request.Capacity,
		)
		if err != nil {
			if errors.Is(err, storage.ErrPlanLimit) {
				api.ErrorJSON(w, api.CodeForbidden, "room limit for current plan", http.StatusForbidden)
				return
			}
			_, line, fname := tracer.Trace()
			log.Error("failed to create room", "func", fname, "line", line, "err", err)
			api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(Response{
			Room: model.Room{
				ID:           id,
				Name:         request.Name,
				Description:  request.Description,
				Capacity:     request.Capacity,
				CreatedAt:    createdAt.UTC().Format(time.RFC3339),
				PriceKopecks: 100000,
			},
		})
	}
}
