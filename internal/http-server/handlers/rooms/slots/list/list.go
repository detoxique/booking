package slotslist

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/domain/model"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/api"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/service"
	"github.com/go-chi/chi"
)

type Response struct {
	Slots []*model.Slot `json:"slots"`
}

type SlotsService interface {
	SlotsData(
		ctx context.Context,
		date time.Time,
		roomId string,
	) ([]*model.Slot, error)
}

func New(log *slog.Logger, slotsService SlotsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roomId := chi.URLParam(r, "roomid")

		dataParam := r.URL.Query().Get("date")

		if dataParam == "" {
			api.ErrorJSON(w, api.CodeInvalidRequest, "invalid date", http.StatusBadRequest)
			return
		}

		date, err := time.Parse("2006-01-02", dataParam)
		if err != nil {
			log.Error("failed to parse date", "err", err)
			api.ErrorJSON(w, api.CodeInvalidRequest, "invalid date", http.StatusBadRequest)
			return
		}

		slots, err := slotsService.SlotsData(r.Context(), date, roomId)
		if err != nil {
			if errors.Is(err, service.ErrInvalidRoom) {
				api.ErrorJSON(w, api.CodeRoomNotFound, "room not found", http.StatusNotFound)
				return
			}
			api.ErrorJSON(w, api.CodeInternal, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Response{
			Slots: slots,
		})
	}
}
