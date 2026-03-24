package dummylogin

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/tracer"
	"github.com/go-playground/validator"
)

type UserService interface {
	DummyLogin(
		ctx context.Context,
		role string,
	) (token string, err error)
}

type Request struct {
	Role string `json:"role" validate:"required,oneof=admin user"`
}

type Response struct {
	Token string `json:"token"`
}

func New(log *slog.Logger, userService UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, _, fname := tracer.Trace()
		log = log.With(
			slog.String("func", fname),
		)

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
			api.ErrorJSON(w, api.CodeInvalidRequest, "invalid role value", http.StatusBadRequest)
			return
		}

		token, err := userService.DummyLogin(r.Context(), request.Role)
		if err != nil {
			_, line, fname := tracer.Trace()
			log.Error("failed to generate token", "func", fname, "line", line, "err", err)
			api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Response{
			Token: token,
		})
	}
}
