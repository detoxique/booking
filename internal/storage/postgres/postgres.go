package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/config"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/domain/model"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/lib/tracer"
	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage"
)

const (
	ForeignKeyViolationCode = "23503"
)

type Storage struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, cfg *config.DBConfig) (*Storage, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	ctxPing, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctxPing); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return &Storage{
		pool: pool,
	}, nil
}

func (s *Storage) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
}

func (s *Storage) CreateUser(
	ctx context.Context,
	email,
	role,
	passHash string,
) (id string, createdAt time.Time, err error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		_, line, fname := tracer.Trace()
		return "", time.Time{}, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	var exists bool
	err = tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`,
		email,
	).Scan(&exists)
	if err != nil {
		_, line, fname := tracer.Trace()
		return "", time.Time{}, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	if exists {
		return "", time.Time{}, storage.ErrEmailAlreadyExists
	}

	err = tx.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, role)
	VALUES ($1, $2, $3)
	RETURNING id, created_at`,
		email, passHash, role).Scan(&id, &createdAt)
	if err != nil {
		_, line, fname := tracer.Trace()
		return "", time.Time{}, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	if err = tx.Commit(ctx); err != nil {
		_, line, fname := tracer.Trace()
		return "", time.Time{}, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	return id, createdAt, nil
}

func (s *Storage) CreateRoom(
	ctx context.Context,
	name,
	description string,
	capacity int,
) (id string, createdAt time.Time, err error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		_, line, fname := tracer.Trace()
		return "", time.Time{}, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()
	var plan string
	if err = tx.QueryRow(ctx, `SELECT plan FROM coworkings WHERE id = $1 FOR UPDATE`, coworkingID(ctx)).Scan(&plan); err != nil {
		return "", time.Time{}, err
	}
	var count int
	if err = tx.QueryRow(ctx, `SELECT COUNT(*) FROM rooms WHERE coworking_id = $1`, coworkingID(ctx)).Scan(&count); err != nil {
		return "", time.Time{}, err
	}
	limit := 2
	if plan == "starter" {
		limit = 10
	}
	if plan == "pro" {
		limit = 50
	}
	if count >= limit {
		return "", time.Time{}, storage.ErrPlanLimit
	}

	err = tx.QueryRow(ctx,
		`INSERT INTO rooms (name, description, capacity, coworking_id)
	VALUES ($1, $2, $3, $4)
	RETURNING id, created_at`,
		name, description, capacity, coworkingID(ctx)).Scan(&id, &createdAt)
	if err != nil {
		_, line, fname := tracer.Trace()
		return "", time.Time{}, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	if err = tx.Commit(ctx); err != nil {
		_, line, fname := tracer.Trace()
		return "", time.Time{}, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	return id, createdAt, nil
}

func (s *Storage) UserData(
	ctx context.Context,
	email string,
) (id, role, passHash string, err error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		_, line, fname := tracer.Trace()
		return "", "", "", fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	err = tx.QueryRow(ctx,
		`SELECT id, role, password_hash FROM users WHERE email = $1`,
		email).Scan(&id, &role, &passHash)
	if err != nil {
		_, line, fname := tracer.Trace()
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", "", fmt.Errorf("%s: %d: %w", fname, line, storage.ErrUserNotExists)
		}

		return "", "", "", fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	if err = tx.Commit(ctx); err != nil {
		_, line, fname := tracer.Trace()
		return "", "", "", fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	return id, role, passHash, nil
}

func (s *Storage) RoomsData(
	ctx context.Context,
) ([]*model.Room, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	rows, err := tx.Query(ctx,
		`SELECT id, name, description, capacity, created_at, price_kopecks, restricted FROM rooms WHERE coworking_id = $1`, coworkingID(ctx))
	if err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w", fname, line, err)
	}
	defer rows.Close()

	rooms := make([]*model.Room, 0)
	_, line, fname := tracer.Trace()
	for rows.Next() {
		var room model.Room
		var description sql.NullString
		var capacity sql.NullInt32
		var createdAt time.Time
		if err = rows.Scan(
			&room.ID,
			&room.Name,
			&description,
			&capacity,
			&createdAt,
			&room.PriceKopecks,
			&room.Restricted,
		); err != nil {
			return nil, fmt.Errorf("%s: %d: %w", fname, line, err)
		}

		if description.Valid {
			room.Description = description.String
		}
		if capacity.Valid {
			room.Capacity = int(capacity.Int32)
		}
		room.CreatedAt = createdAt.UTC().Format(time.RFC3339)

		rooms = append(rooms, &room)
	}

	if err = tx.Commit(ctx); err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	return rooms, nil
}

func (s *Storage) CreateSchedule(
	ctx context.Context,
	schedule *model.Schedule,
) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		_, line, fname := tracer.Trace()
		return fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	for _, day := range schedule.DaysOfWeek {
		_, err = tx.Exec(ctx,
			`INSERT INTO schedule (room_id, day_of_week, start_time, end_time)
			SELECT id, $2, $3, $4 FROM rooms WHERE id = $1 AND coworking_id = $5`,
			schedule.RoomId,
			day,
			schedule.StartTime,
			schedule.EndTime,
			coworkingID(ctx),
		)
		if err != nil {
			var pgErr *pgconn.PgError
			_, line, fname := tracer.Trace()
			if errors.As(err, &pgErr) {
				if pgErr.Code == ForeignKeyViolationCode {
					return fmt.Errorf("%s: %w", fname, storage.ErrRoomNotExists)
				}
			}

			return fmt.Errorf("%s: %d: %w", fname, line, err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		_, line, fname := tracer.Trace()
		return fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	return nil
}

func (s *Storage) IsScheduleExists(
	ctx context.Context,
	roomId string,
) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM rooms WHERE id = $1 AND coworking_id = $2)`,
		roomId, coworkingID(ctx),
	).Scan(&exists)
	if err != nil {
		_, line, fname := tracer.Trace()
		return false, fmt.Errorf("%s: %d: %w: roomId: %s", fname, line, err, roomId)
	}

	if !exists {
		_, _, fname := tracer.Trace()
		return false, fmt.Errorf("%s: %w", fname, storage.ErrRoomNotExists)
	}

	err = s.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM schedule WHERE room_id = $1)`,
		roomId,
	).Scan(&exists)

	if err != nil {
		_, line, fname := tracer.Trace()
		return false, fmt.Errorf("%s: %d: %w: roomId: %s", fname, line, err, roomId)
	}

	return exists, nil
}

func (s *Storage) CreateSlots(ctx context.Context, slots []*model.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		_, line, fname := tracer.Trace()
		return fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	stmt := `INSERT INTO slots (room_id, time_from, time_to)
             VALUES ($1, $2, $3)
             ON CONFLICT (room_id, time_from) DO NOTHING`

	for _, slot := range slots {
		slot.Start = slot.Start.UTC()
		slot.End = slot.End.UTC()

		_, err = tx.Exec(ctx,
			stmt,
			slot.RoomID,
			slot.Start,
			slot.End,
		)
		if err != nil {
			_, line, fname := tracer.Trace()
			return fmt.Errorf("%s: %d: %w", fname, line, err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		_, line, fname := tracer.Trace()
		return fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	return nil
}

func (s *Storage) SchedulesByRoom(
	ctx context.Context,
	roomID string,
) ([]*model.Schedule, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, room_id, day_of_week, start_time, end_time
         FROM schedule
         WHERE room_id = $1`,
		roomID,
	)
	if err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w: roomId: %s", fname, line, err, roomID)
	}
	defer rows.Close()

	var schedules []*model.Schedule
	for rows.Next() {
		var sch model.Schedule
		if err := rows.Scan(&sch.ID, &sch.RoomId, &sch.DayOfWeek, &sch.StartTime, &sch.EndTime); err != nil {
			_, line, fname := tracer.Trace()
			return nil, fmt.Errorf("%s: %d: %w", fname, line, err)
		}
		schedules = append(schedules, &sch)
	}

	if err := rows.Err(); err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	return schedules, nil
}

func (s *Storage) SlotsData(
	ctx context.Context,
	roomID string,
	date time.Time,
) ([]*model.Slot, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM rooms WHERE id = $1 AND coworking_id = $2)`,
		roomID, coworkingID(ctx),
	).Scan(&exists)
	if err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w: roomId: %s", fname, line, err, roomID)
	}
	if !exists {
		return nil, storage.ErrRoomNotExists
	}

	rows, err := s.pool.Query(ctx,
		`SELECT s.id, s.room_id, s.time_from, s.time_to
         FROM slots s
         LEFT JOIN bookings b ON s.id = b.slot_id AND (b.status = 'active' OR (b.status = 'pending_payment' AND b.payment_expires_at > NOW()))
         WHERE s.room_id = $1
           AND s.time_from::date = $2
           AND b.id IS NULL`,
		roomID, date.Format("2006-01-02"),
	)
	if err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w: roomId: %s, date: %s", fname, line, err, roomID, date.Format("2006-01-02"))
	}
	defer rows.Close()

	var slots []*model.Slot
	for rows.Next() {
		var sl model.Slot
		if err := rows.Scan(&sl.ID, &sl.RoomID, &sl.Start, &sl.End); err != nil {
			_, line, fname := tracer.Trace()
			return nil, fmt.Errorf("%s: %d: %w", fname, line, err)
		}
		sl.Start = sl.Start.UTC()
		sl.End = sl.End.UTC()
		slots = append(slots, &sl)
	}

	if err := rows.Err(); err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	return slots, nil
}

func (s *Storage) CreateBooking(
	ctx context.Context,
	slotId,
	userId string,
) (id string, createdAt time.Time, err error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		_, line, fname := tracer.Trace()
		return "", time.Time{}, fmt.Errorf("%s: %d: %w: slotId: %s", fname, line, err, slotId)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	var timeFrom, timeTo time.Time
	err = tx.QueryRow(ctx,
		`SELECT s.time_from, s.time_to FROM slots s JOIN rooms r ON r.id = s.room_id WHERE s.id = $1 AND r.coworking_id = $2 FOR UPDATE OF s`,
		slotId, coworkingID(ctx),
	).Scan(&timeFrom, &timeTo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", time.Time{}, storage.ErrSlotNotExists
		}
		_, line, fname := tracer.Trace()
		return "", time.Time{}, fmt.Errorf("%s: %d: %w: slotId: %s", fname, line, err, slotId)
	}

	now := time.Now().UTC()
	if !timeFrom.After(now) {
		return "", time.Time{}, storage.ErrPastSlot
	}
	var allowed bool
	err = tx.QueryRow(ctx, `SELECT NOT r.restricted OR EXISTS (
		SELECT 1 FROM room_access a WHERE a.room_id = r.id AND a.user_id = $2::uuid
	) FROM rooms r JOIN slots s ON s.room_id = r.id WHERE s.id = $1`, slotId, userId).Scan(&allowed)
	if err != nil {
		return "", time.Time{}, err
	}
	if !allowed {
		return "", time.Time{}, storage.ErrForbidden
	}
	_, err = tx.Exec(ctx, `UPDATE bookings SET status = 'expired'
		WHERE slot_id = $1 AND status = 'pending_payment' AND payment_expires_at <= NOW()`, slotId)
	if err != nil {
		return "", time.Time{}, err
	}

	var activeBookingExists bool
	err = tx.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM bookings WHERE slot_id = $1 AND status IN ('active', 'pending_payment'))`,
		slotId,
	).Scan(&activeBookingExists)
	if err != nil {
		_, line, fname := tracer.Trace()
		return "", time.Time{}, fmt.Errorf("%s: %d: %w: slotId: %s", fname, line, err, slotId)
	}
	if activeBookingExists {
		return "", time.Time{}, storage.ErrSlotAlreadyBooked
	}

	err = tx.QueryRow(ctx,
		`INSERT INTO bookings (slot_id, user_id, status, payment_expires_at, price_kopecks)
		 SELECT $1, $2, 'pending_payment', NOW() + INTERVAL '15 minutes', r.price_kopecks
		 FROM slots s JOIN rooms r ON r.id = s.room_id WHERE s.id = $1 AND r.coworking_id = $3
         RETURNING id, created_at`,
		slotId, userId, coworkingID(ctx),
	).Scan(&id, &createdAt)
	if err != nil {
		_, line, fname := tracer.Trace()
		return "", time.Time{}, fmt.Errorf("%s: %d: %w: slotId: %s, userId: %s", fname, line, err, slotId, userId)
	}

	if err = tx.Commit(ctx); err != nil {
		_, line, fname := tracer.Trace()
		return "", time.Time{}, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	return id, createdAt.UTC(), nil
}

func (s *Storage) BookingsList(
	ctx context.Context,
	page,
	pageSize int,
) (bookings []*model.Booking, total int, err error) {
	offset := (page - 1) * pageSize

	err = s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM bookings b JOIN slots s ON s.id = b.slot_id JOIN rooms r ON r.id = s.room_id WHERE r.coworking_id = $1`, coworkingID(ctx),
	).Scan(&total)
	if err != nil {
		_, line, fname := tracer.Trace()
		return nil, 0, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	rows, err := s.pool.Query(ctx,
		`SELECT b.id, b.slot_id, b.user_id, b.status, b.created_at, s.room_id, s.time_from, s.time_to, b.payment_expires_at, b.price_kopecks
		 FROM bookings b JOIN slots s ON s.id = b.slot_id JOIN rooms r ON r.id = s.room_id
		 WHERE r.coworking_id = $3 ORDER BY b.created_at DESC
		 LIMIT $1 OFFSET $2`,
		pageSize, offset, coworkingID(ctx),
	)
	if err != nil {
		_, line, fname := tracer.Trace()
		return nil, 0, fmt.Errorf("%s: %d: %w", fname, line, err)
	}
	defer rows.Close()

	bookings = make([]*model.Booking, 0, pageSize)

	for rows.Next() {
		var b model.Booking

		var createdAt, startsAt, endsAt time.Time
		var expires *time.Time
		err = rows.Scan(
			&b.ID,
			&b.SlotID,
			&b.UserID,
			&b.Status,
			&createdAt,
			&b.RoomID,
			&startsAt,
			&endsAt,
			&expires,
			&b.PriceKopecks,
		)
		if err != nil {
			_, line, fname := tracer.Trace()
			return nil, 0, fmt.Errorf("%s: %d: %w", fname, line, err)
		}
		b.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		b.StartsAt = startsAt.UTC().Format(time.RFC3339)
		b.EndsAt = endsAt.UTC().Format(time.RFC3339)
		if expires != nil {
			value := expires.UTC().Format(time.RFC3339)
			b.PaymentExpiresAt = &value
		}

		bookings = append(bookings, &b)
	}

	if err = rows.Err(); err != nil {
		_, line, fname := tracer.Trace()
		return nil, 0, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	return bookings, total, nil
}

func (s *Storage) MyBookings(
	ctx context.Context,
	userID string,
) (bookings []*model.Booking, err error) {

	now := time.Now().UTC()

	rows, err := s.pool.Query(ctx,
		`SELECT b.id, b.slot_id, b.user_id, b.status, b.created_at, s.room_id, s.time_from, s.time_to, b.payment_expires_at, b.price_kopecks
		 FROM bookings b
		 JOIN slots s ON s.id = b.slot_id JOIN rooms r ON r.id = s.room_id
		 WHERE b.user_id = $1
		   AND s.time_from >= $2
		   AND r.coworking_id = $3
		 ORDER BY s.time_from ASC`,
		userID, now, coworkingID(ctx),
	)
	if err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w: userID: %s", fname, line, err, userID)
	}
	defer rows.Close()

	bookings = make([]*model.Booking, 0)

	for rows.Next() {
		var b model.Booking
		var createdAt, startsAt, endsAt time.Time
		var expires *time.Time

		err = rows.Scan(
			&b.ID,
			&b.SlotID,
			&b.UserID,
			&b.Status,
			&createdAt,
			&b.RoomID,
			&startsAt,
			&endsAt,
			&expires,
			&b.PriceKopecks,
		)
		if err != nil {
			_, line, fname := tracer.Trace()
			return nil, fmt.Errorf("%s: %d: %w: userID: %s", fname, line, err, userID)
		}
		b.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		b.StartsAt = startsAt.UTC().Format(time.RFC3339)
		b.EndsAt = endsAt.UTC().Format(time.RFC3339)
		if expires != nil {
			value := expires.UTC().Format(time.RFC3339)
			b.PaymentExpiresAt = &value
		}

		bookings = append(bookings, &b)
	}

	if err = rows.Err(); err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w: userID: %s", fname, line, err, userID)
	}

	return bookings, nil
}

func (s *Storage) Cancel(
	ctx context.Context,
	bookingID,
	userID string,
) (b *model.Booking, err error) {

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w: bookingID: %s", fname, line, err, bookingID)
	}
	defer tx.Rollback(ctx)

	var booking model.Booking
	var createdAt, startsAt, endsAt time.Time

	err = tx.QueryRow(ctx,
		`SELECT b.id, b.slot_id, b.user_id, b.status, b.created_at, s.room_id, s.time_from, s.time_to, b.price_kopecks
		 FROM bookings b JOIN slots s ON s.id = b.slot_id JOIN rooms r ON r.id = s.room_id
		 WHERE b.id = $1 AND r.coworking_id = $2 FOR UPDATE OF b`,
		bookingID, coworkingID(ctx),
	).Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&booking.Status,
		&createdAt,
		&booking.RoomID,
		&startsAt,
		&endsAt,
		&booking.PriceKopecks,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, storage.ErrBookingNotExists
		}
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w: bookingID: %s", fname, line, err, bookingID)
	}

	booking.CreatedAt = createdAt.UTC().Format(time.RFC3339)
	booking.StartsAt = startsAt.UTC().Format(time.RFC3339)
	booking.EndsAt = endsAt.UTC().Format(time.RFC3339)

	if booking.UserID != userID {
		return nil, storage.ErrUserNotOwnBooking
	}

	if booking.Status == "cancelled" {
		return &booking, nil
	}
	if booking.Status == "expired" {
		return &booking, nil
	}

	err = tx.QueryRow(ctx,
		`UPDATE bookings
		 SET status = 'cancelled'
		 WHERE id = $1
		 RETURNING id, slot_id, user_id, status`,
		bookingID,
	).Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&booking.Status,
	)
	if err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w: bookingID: %s", fname, line, err, bookingID)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM booking_qr WHERE booking_id = $1`, bookingID); err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		_, line, fname := tracer.Trace()
		return nil, fmt.Errorf("%s: %d: %w", fname, line, err)
	}

	return &booking, nil
}
