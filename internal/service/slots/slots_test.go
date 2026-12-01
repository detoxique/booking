package slots

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/domain/model"
)

type scheduleFixture struct{ saved []*model.Slot }

func (f *scheduleFixture) RoomsData(context.Context) ([]*model.Room, error) {
	return []*model.Room{{ID: "room-id"}}, nil
}
func (f *scheduleFixture) SchedulesByRoom(context.Context, string) ([]*model.Schedule, error) {
	return []*model.Schedule{{DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7}, StartTime: "09:00:00", EndTime: "10:00:00"}}, nil
}
func (f *scheduleFixture) SlotsData(context.Context, string, time.Time) ([]*model.Slot, error) {
	return nil, nil
}
func (f *scheduleFixture) CreateSlots(_ context.Context, slots []*model.Slot) error {
	f.saved = slots
	return nil
}

func TestGenerateSlotsIncludesFinalHalfHour(t *testing.T) {
	f := &scheduleFixture{}
	svc := New(slog.New(slog.NewTextHandler(io.Discard, nil)), f, f)
	if err := svc.GenerateSlots(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	if len(f.saved) != 2 {
		t.Fatalf("got %d slots, want 2", len(f.saved))
	}
	if f.saved[0].Start.Location() != time.UTC || f.saved[1].End.Hour() != 10 {
		t.Fatalf("unexpected UTC slot range: %v - %v", f.saved[0].Start, f.saved[1].End)
	}
}
