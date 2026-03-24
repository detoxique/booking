package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/config"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/auth/dummylogin"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/auth/login"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/auth/register"
	cancelbooking "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/booking/cancel"
	bookingcreate "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/booking/create"
	bookingslist "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/booking/list"
	mybookings "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/booking/my"
	createschedule "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/booking/schedule/create"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/rooms/create"
	roomslist "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/rooms/list"
	slotslist "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/handlers/rooms/slots/list"
	middleware "github.com/avito-internships/test-backend-1-detoxique/service/internal/http-server/middleware/auth"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/jwt"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/service/auth"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/service/booking"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/service/slots"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage/postgres"
)

func main() {
	cfg := config.MustLoad()

	log := setupLogger(cfg.Env)

	storage, err := postgres.New(context.Background(), &cfg.DB)
	if err != nil {
		panic("failed to create storage")
	}

	jwtManager := jwt.New(cfg.Secret, cfg.TokenTTL)

	userService := auth.New(log, storage, storage, jwtManager)
	bookingService := booking.New(log, storage, storage)
	slotsService := slots.New(log, storage, storage)

	StartSlotGenerator(context.Background(), log, slotsService)

	router := chi.NewRouter()

	router.Post("/register", register.New(log, userService))
	router.Post("/login", login.New(log, userService))
	router.Post("/dummyLogin", dummylogin.New(log, userService))

	router.Route("/rooms", func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(jwtManager))

		r.Get("/list", roomslist.New(log, bookingService))
		r.Get("/{roomid}/slots/list", slotslist.New(log, slotsService))

		r.Post("/create", create.New(log, bookingService))
		r.Post("/{roomid}/schedule/create", createschedule.New(log, bookingService))
	})

	router.Route("/bookings", func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(jwtManager))

		r.Get("/list", bookingslist.New(log, bookingService))
		r.Get("/my", mybookings.New(log, bookingService))

		r.Post("/create", bookingcreate.New(log, bookingService))
		r.Post("/{bookingId}/cancel", cancelbooking.New(log, bookingService))
	})

	router.Get("/_info", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	server := &http.Server{
		Addr:         cfg.Server.Address,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	go func() {
		log.Info("Starting server on " + cfg.Server.Address)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("Failed to start server: " + err.Error())
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error("Server forced to shutdown: " + err.Error())
	}

	log.Info("Server exited")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case "local":
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case "dev":
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case "prod":
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	default:
		panic("unknown environment: " + env)
	}

	return log
}

func StartSlotGenerator(ctx context.Context, log *slog.Logger, service *slots.SlotService) {
	ticker := time.NewTicker(30 * time.Minute)
	err := service.GenerateSlots(ctx, 14)
	if err != nil {
		log.Error("slot generation failed", "err", err)
	}

	go func() {
		for {
			select {
			case <-ticker.C:
				err := service.GenerateSlots(ctx, 14)
				if err != nil {
					log.Error("slot generation failed", "err", err)
				}
			case <-ctx.Done():
				return
			}
		}
	}()
}
