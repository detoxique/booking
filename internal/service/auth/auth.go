package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/crypt"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/jwt"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/tracer"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/service"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage"
)

type UserSaver interface {
	CreateUser(
		ctx context.Context,
		email,
		role,
		passHash string,
	) (id string, createdAt time.Time, err error)
}

type UserProvider interface {
	UserData(
		ctx context.Context,
		email string,
	) (id, role, passHash string, err error)
}

type UserService struct {
	log          *slog.Logger
	userRaver    UserSaver
	userProvider UserProvider
	jwtManager   *jwt.JWTManager
}

func New(
	log *slog.Logger,
	userRaver UserSaver,
	userProvider UserProvider,
	jwtManager *jwt.JWTManager,
) *UserService {
	return &UserService{
		log:          log,
		userRaver:    userRaver,
		userProvider: userProvider,
		jwtManager:   jwtManager,
	}
}

func (s *UserService) Register(
	ctx context.Context,
	email,
	role,
	password string,
) (id string, createdAt time.Time, err error) {
	hashPassword, err := crypt.HashPassword(password)
	if err != nil {
		_, line, fname := tracer.Trace()
		s.log.Error("failed to hash password", fname, line)
		return "", time.Time{}, fmt.Errorf("%s: %w", fname, err)
	}

	id, createdAt, err = s.userRaver.CreateUser(
		ctx,
		email,
		role,
		hashPassword,
	)
	if err != nil {
		_, line, fname := tracer.Trace()
		s.log.Error("failed to create user", "func", fname, "line", line, "err", err)
		return "", time.Time{}, fmt.Errorf("%s: %w", fname, err)
	}

	return id, createdAt, nil
}

func (s *UserService) Login(
	ctx context.Context,
	email,
	password string,
) (token string, err error) {
	userID, role, passHash, err := s.userProvider.UserData(ctx, email)
	if err != nil {
		_, line, fname := tracer.Trace()
		if errors.Is(err, storage.ErrUserNotExists) {
			return "", fmt.Errorf("%s: %w", fname, service.ErrInvalidCredentials)
		}

		s.log.Error("failed to get hash", "func", fname, "line", line, "err", err)
		return "", fmt.Errorf("%s: %w", fname, err)
	}

	if match := crypt.CheckPassword(password, passHash); !match {
		_, _, fname := tracer.Trace()
		return "", fmt.Errorf("%s: %w", fname, service.ErrInvalidCredentials)
	}

	token, err = s.jwtManager.Generate(userID, role)
	if err != nil {
		_, line, fname := tracer.Trace()
		s.log.Error("failed to generate token", "func", fname, "line", line, "err", err)
		return "", fmt.Errorf("%s: %w", fname, err)
	}

	return token, nil
}

func (s *UserService) DummyLogin(
	ctx context.Context,
	role string,
) (token string, err error) {
	uid := "6fadfe4a-1cd6-42c8-9069-d7f7596df4db"
	if role == "admin" {
		uid = "3d8215c0-973f-47a1-ae8e-f82977a08a2b"
	}
	token, err = s.jwtManager.Generate(uid, role)
	if err != nil {
		_, line, fname := tracer.Trace()
		s.log.Error("failed to generate token", "func", fname, "line", line, "err", err)
		return "", fmt.Errorf("%s: %w", fname, err)
	}

	return token, nil
}
