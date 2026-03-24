package register

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-playground/validator"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/domain/model"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/tracer"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage"
)

type UserService interface {
	Register(
		ctx context.Context,
		email,
		role,
		password string,
	) (id string, createdAt time.Time, err error)
}

type Request struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password"`
	Role     string `json:"role" validate:"required,oneof=admin user"`
}

type Response struct {
	User model.User `json:"user"`
}

func New(log *slog.Logger, userService UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _, fname := tracer.Trace()
		log = log.With(
			slog.String("func", fname),
		)

		w.Header().Set("Content-Type", "application/json")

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

		id, createdAt, err := userService.Register(
			r.Context(),
			request.Email,
			request.Role,
			request.Password,
		)
		if err != nil {
			if errors.Is(err, storage.ErrEmailAlreadyExists) {
				api.ErrorJSON(w, api.CodeInvalidRequest, "email already taken", http.StatusBadRequest)
				return
			}
			api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(Response{
			User: model.User{
				ID:        id,
				Email:     request.Email,
				Role:      request.Role,
				CreatedAt: createdAt.String(),
			},
		})
	}
}
