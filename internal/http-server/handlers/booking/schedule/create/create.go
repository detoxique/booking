package createschedule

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
	"github.com/go-playground/validator"
)

type Request = model.Schedule

type Response struct {
	Schedule model.Schedule `json:"schedule"`
}

type BookingService interface {
	CreateSchedule(
		ctx context.Context,
		schedule *model.Schedule,
	) error
}

func New(log *slog.Logger, bookingService BookingService, generateSlots ...func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomId := chi.URLParam(r, "roomid")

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

		request.RoomId = roomId

		err = bookingService.CreateSchedule(
			r.Context(),
			&request,
		)
		if err != nil {
			_, line, fname := tracer.Trace()

			if errors.Is(err, service.ErrScheduleExists) {
				api.ErrorJSON(w, api.CodeInvalidRequest, "schedule already exists", http.StatusConflict)
				return
			} else if errors.Is(err, service.ErrInvalidDay) {
				api.ErrorJSON(w, api.CodeInvalidRequest, "invalid day value", http.StatusBadRequest)
				return
			} else if errors.Is(err, service.ErrInvalidRoom) {
				api.ErrorJSON(w, api.CodeInvalidRequest, "room not found", http.StatusNotFound)
				return
			}

			log.Error("failed to create room", "func", fname, "line", line, "err", err)
			api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
			return
		}
		if len(generateSlots) > 0 {
			if err := generateSlots[0](r.Context()); err != nil {
				log.Error("failed to generate slots after schedule creation", "err", err)
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(Response{
			Schedule: model.Schedule{
				RoomId:     roomId,
				DaysOfWeek: request.DaysOfWeek,
				StartTime:  request.StartTime,
				EndTime:    request.EndTime,
			},
		})
	}
}
