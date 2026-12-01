package booking

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/domain/model"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/tracer"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/service"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage"
)

type BookingSaver interface {
	CreateRoom(
		ctx context.Context,
		name,
		description string,
		capacity int,
	) (id string, createdAt time.Time, err error)
	CreateSchedule(
		ctx context.Context,
		schedule *model.Schedule,
	) error
	CreateBooking(
		ctx context.Context,
		slotId,
		userId string,
	) (id string, createdAt time.Time, err error)
	Cancel(
		ctx context.Context,
		bookingID,
		userID string,
	) (*model.Booking, error)
}

type BookingProvider interface {
	RoomsData(
		ctx context.Context,
	) ([]*model.Room, error)
	IsScheduleExists(
		ctx context.Context,
		roomId string,
	) (bool, error)
	BookingsList(
		ctx context.Context,
		page,
		pageSize int,
	) (bookings []*model.Booking, total int, err error)
	MyBookings(
		ctx context.Context,
		userID string,
	) ([]*model.Booking, error)
}

type BookingService struct {
	log             *slog.Logger
	bookingSaver    BookingSaver
	bookingProvider BookingProvider
}

func New(
	log *slog.Logger,
	bookingSaver BookingSaver,
	bookingProvider BookingProvider,
) *BookingService {
	return &BookingService{
		log:             log,
		bookingSaver:    bookingSaver,
		bookingProvider: bookingProvider,
	}
}

func (s *BookingService) CreateRoom(
	ctx context.Context,
	name,
	description string,
	capacity int,
) (id string, createdAt time.Time, err error) {
	id, createdAt, err = s.bookingSaver.CreateRoom(
		ctx,
		name,
		description,
		capacity,
	)
	if err != nil {
		_, line, fname := tracer.Trace()
		s.log.Error("failed to create room", "func", fname, "line", line, "err", err)
		return "", time.Time{}, fmt.Errorf("%s: %w", fname, err)
	}
	return id, createdAt, nil
}

func (s *BookingService) RoomsList(
	ctx context.Context,
) ([]*model.Room, error) {
	rooms, err := s.bookingProvider.RoomsData(ctx)
	if err != nil {
		_, line, fname := tracer.Trace()
		s.log.Error("failed to get rooms list", "func", fname, "line", line, "err", err)
		return nil, fmt.Errorf("%s: %w", fname, err)
	}

	return rooms, nil
}

func (s *BookingService) CreateSchedule(
	ctx context.Context,
	schedule *model.Schedule,
) error {
	isScheduleExists, err := s.bookingProvider.IsScheduleExists(ctx, schedule.RoomId)
	if err != nil {
		_, line, fname := tracer.Trace()
		if errors.Is(err, storage.ErrRoomNotExists) {
			return fmt.Errorf("%s: %w", fname, service.ErrInvalidRoom)
		}
		s.log.Error("failed to get rooms list", "func", fname, "line", line, "err", err)
		return fmt.Errorf("%s: %w", fname, err)
	}

	if isScheduleExists {
		_, line, fname := tracer.Trace()
		s.log.Error("failed to check if schedule exists", "func", fname, "line", line, "err", err)
		return fmt.Errorf("%s: %w", fname, service.ErrScheduleExists)
	}

	for _, day := range schedule.DaysOfWeek {
		if day < 1 || day > 7 {
			_, _, fname := tracer.Trace()
			return fmt.Errorf("%s: %w", fname, service.ErrInvalidDay)
		}
	}

	err = s.bookingSaver.CreateSchedule(ctx, schedule)
	if err != nil {
		_, line, fname := tracer.Trace()
		s.log.Error("failed to create schedule", "func", fname, "line", line, "err", err)
		return fmt.Errorf("%s: %w", fname, err)
	}

	return nil
}

func (s *BookingService) CreateBooking(
	ctx context.Context,
	slotId,
	userId string,
) (id string, createdAt time.Time, err error) {
	id, createdAt, err = s.bookingSaver.CreateBooking(
		ctx,
		slotId,
		userId,
	)
	if err != nil {
		_, line, fname := tracer.Trace()
		if errors.Is(err, storage.ErrSlotNotExists) {
			return "", time.Time{}, fmt.Errorf("%s: %w", fname, service.ErrInvalidSlot)
		} else if errors.Is(err, storage.ErrSlotAlreadyBooked) {
			return "", time.Time{}, fmt.Errorf("%s: %w", fname, service.ErrBusySlot)
		} else if errors.Is(err, storage.ErrForbidden) {
			return "", time.Time{}, fmt.Errorf("%s: %w", fname, service.ErrForbidden)
		} else if errors.Is(err, storage.ErrPastSlot) {
			return "", time.Time{}, fmt.Errorf("%s: %w", fname, service.ErrPastSlot)
		}
		s.log.Error("failed to get rooms list", "func", fname, "line", line, "err", err)
		return "", time.Time{}, fmt.Errorf("%s: %w", fname, err)
	}

	return id, createdAt, nil
}

func (s *BookingService) BookingsList(
	ctx context.Context,
	page,
	pageSize int,
) (bookings []*model.Booking, total int, err error) {
	bookings, total, err = s.bookingProvider.BookingsList(ctx, page, pageSize)
	if err != nil {
		_, line, fname := tracer.Trace()
		s.log.Error("failed to get bookings list", "func", fname, "line", line, "err", err)
		return nil, 0, fmt.Errorf("%s: %w", fname, err)
	}

	return bookings, total, nil
}

func (s *BookingService) MyBookings(
	ctx context.Context,
	userID string,
) ([]*model.Booking, error) {
	bookings, err := s.bookingProvider.MyBookings(ctx, userID)
	if err != nil {
		_, line, fname := tracer.Trace()
		s.log.Error("failed to get my bookings list", "func", fname, "line", line, "err", err)
		return nil, fmt.Errorf("%s: %w", fname, err)
	}

	return bookings, nil
}

func (s *BookingService) Cancel(
	ctx context.Context,
	bookingID,
	userID string,
) (*model.Booking, error) {
	booking, err := s.bookingSaver.Cancel(ctx, bookingID, userID)
	if err != nil {
		_, line, fname := tracer.Trace()

		if errors.Is(err, storage.ErrUserNotOwnBooking) {
			return nil, service.ErrUserNotOwnBooking
		} else if errors.Is(err, storage.ErrBookingNotExists) {
			return nil, service.ErrInvalidBooking
		}

		s.log.Error("failed to get my bookings list", "func", fname, "line", line, "err", err)
		return nil, fmt.Errorf("%s: %w", fname, err)
	}

	return booking, nil
}
