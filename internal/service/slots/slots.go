package slots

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

type SlotSaver interface {
	CreateSlots(ctx context.Context, slots []*model.Slot) error
}

type ScheduleProvider interface {
	RoomsData(ctx context.Context) ([]*model.Room, error)
	SchedulesByRoom(ctx context.Context, roomID string) ([]*model.Schedule, error)
	SlotsData(ctx context.Context, roomID string, date time.Time) ([]*model.Slot, error)
}

type SlotService struct {
	log      *slog.Logger
	provider ScheduleProvider
	saver    SlotSaver
}

func New(
	log *slog.Logger,
	provider ScheduleProvider,
	saver SlotSaver,
) *SlotService {
	return &SlotService{
		log:      log,
		provider: provider,
		saver:    saver,
	}
}

func (s *SlotService) GenerateSlots(ctx context.Context, daysAhead int) error {
	rooms, err := s.provider.RoomsData(ctx)
	if err != nil {
		s.log.Error("failed to get rooms data", "err", err)
		return err
	}

	now := time.Now().UTC()
	var allSlots []*model.Slot

	for _, room := range rooms {
		schedules, err := s.provider.SchedulesByRoom(ctx, room.ID)
		if err != nil {
			_, line, fname := tracer.Trace()
			s.log.Error("failed to get schedules", "func", fname, "line", line, "err", err)
			continue
		}

		for _, schedule := range schedules {
			days := schedule.DaysOfWeek
			if len(days) == 0 && schedule.DayOfWeek != 0 {
				days = []int{schedule.DayOfWeek}
			}

			startTime, err := parseClock(schedule.StartTime)
			if err != nil {
				return err
			}
			endTime, err := parseClock(schedule.EndTime)
			if err != nil {
				return err
			}

			for i := 0; i <= daysAhead; i++ {
				date := now.AddDate(0, 0, i)
				weekday := int(date.Weekday())
				if weekday == 0 {
					weekday = 7
				}

				if !contains(days, weekday) {
					continue
				}

				slotStart := time.Date(date.Year(), date.Month(), date.Day(),
					startTime.Hour(), startTime.Minute(), startTime.Second(), 0, time.UTC)
				slotEnd := time.Date(date.Year(), date.Month(), date.Day(),
					endTime.Hour(), endTime.Minute(), endTime.Second(), 0, time.UTC)

				for !slotStart.Add(30 * time.Minute).After(slotEnd) {
					nextSlot := slotStart.Add(30 * time.Minute)

					allSlots = append(allSlots, &model.Slot{
						RoomID: room.ID,
						Start:  slotStart,
						End:    nextSlot,
					})

					slotStart = nextSlot
				}
			}
		}
	}

	if err := s.saver.CreateSlots(ctx, allSlots); err != nil {
		s.log.Error("failed to save slots", "err", err)
		return err
	}

	return nil
}

func contains(arr []int, val int) bool {
	for _, v := range arr {
		if v == val {
			return true
		}
	}
	return false
}

func parseClock(value string) (time.Time, error) {
	for _, layout := range []string{"15:04:05.000000", "15:04:05", "15:04"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, nil
		}
	}
	return time.Parse("15:04:05", value)
}

func (s *SlotService) SlotsData(
	ctx context.Context,
	date time.Time,
	roomId string,
) ([]*model.Slot, error) {
	slots, err := s.provider.SlotsData(ctx, roomId, date)
	if err != nil {
		_, line, fname := tracer.Trace()
		if errors.Is(err, storage.ErrRoomNotExists) {
			return nil, fmt.Errorf("%s: %w", fname, service.ErrInvalidRoom)
		}
		s.log.Error("failed to get slots data", "fname", fname, "line", line, "err", err)
		return nil, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	return slots, nil
}
