package postgres

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/avito-internships/test-backend-1-detoxique/service/internal/storage"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const PriceKopecks = 100000

func (s *Storage) ExpirePendingBookings(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `UPDATE bookings SET status = 'expired'
		WHERE status = 'pending_payment' AND payment_expires_at <= NOW()`)
	return err
}

type PaymentResult struct {
	ID            string `json:"id"`
	BookingID     string `json:"bookingId"`
	Status        string `json:"status"`
	AmountKopecks int    `json:"amountKopecks"`
}

func (s *Storage) RoomAccess(ctx context.Context, roomID string) (bool, []string, error) {
	var restricted bool
	err := s.pool.QueryRow(ctx, `SELECT restricted FROM rooms WHERE id = $1 AND coworking_id = $2`, roomID, coworkingID(ctx)).Scan(&restricted)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil, storage.ErrRoomNotExists
	}
	if err != nil {
		return false, nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT user_id FROM room_access WHERE room_id = $1 ORDER BY user_id`, roomID)
	if err != nil {
		return false, nil, err
	}
	defer rows.Close()
	users := make([]string, 0)
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return false, nil, err
		}
		users = append(users, userID)
	}
	if err := rows.Err(); err != nil {
		return false, nil, err
	}
	return restricted, users, nil
}

func (s *Storage) SetRoomRestricted(ctx context.Context, roomID string, restricted bool) error {
	ct, err := s.pool.Exec(ctx, `UPDATE rooms SET restricted = $2 WHERE id = $1 AND coworking_id = $3`, roomID, restricted, coworkingID(ctx))
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return storage.ErrRoomNotExists
	}
	return nil
}

func (s *Storage) SetRoomGrant(ctx context.Context, roomID, userID string, granted bool) error {
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM rooms WHERE id = $1 AND coworking_id = $2)`, roomID, coworkingID(ctx)).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return storage.ErrRoomNotExists
	}
	if granted {
		_, err := s.pool.Exec(ctx, `INSERT INTO room_access (room_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, roomID, userID)
		return err
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM room_access WHERE room_id = $1 AND user_id = $2`, roomID, userID)
	return err
}

func (s *Storage) PayBooking(ctx context.Context, bookingID, userID, key, outcome string) (PaymentResult, error) {
	result := PaymentResult{BookingID: bookingID}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)
	var owner, status string
	var expires *time.Time
	err = tx.QueryRow(ctx, `SELECT b.user_id, b.status, b.payment_expires_at, b.price_kopecks FROM bookings b
		JOIN slots s ON s.id = b.slot_id JOIN rooms r ON r.id = s.room_id
		WHERE b.id = $1 AND r.coworking_id = $2 FOR UPDATE OF b`, bookingID, coworkingID(ctx)).Scan(&owner, &status, &expires, &result.AmountKopecks)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, storage.ErrBookingNotExists
	}
	if err != nil {
		return result, err
	}
	if owner != userID {
		return result, storage.ErrForbidden
	}
	var oldKey string
	err = tx.QueryRow(ctx, `SELECT id, idempotency_key, status FROM payments WHERE booking_id = $1`, bookingID).Scan(&result.ID, &oldKey, &result.Status)
	if err == nil {
		if oldKey != key {
			return result, storage.ErrPaymentConflict
		}
		return result, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return result, err
	}
	if status != "pending_payment" {
		return result, storage.ErrInvalidPayment
	}
	var allowed bool
	err = tx.QueryRow(ctx, `SELECT NOT r.restricted OR EXISTS (
		SELECT 1 FROM room_access a WHERE a.room_id = r.id AND a.user_id = $2::uuid
	) FROM bookings b JOIN slots sl ON sl.id = b.slot_id JOIN rooms r ON r.id = sl.room_id WHERE b.id = $1`, bookingID, userID).Scan(&allowed)
	if err != nil {
		return result, err
	}
	if !allowed {
		return result, storage.ErrForbidden
	}
	var usedBooking string
	err = tx.QueryRow(ctx, `SELECT booking_id FROM payments WHERE user_id = $1 AND idempotency_key = $2`, userID, key).Scan(&usedBooking)
	if err == nil {
		return result, storage.ErrPaymentConflict
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return result, err
	}
	if expires == nil || !expires.After(time.Now().UTC()) {
		if _, err = tx.Exec(ctx, `UPDATE bookings SET status = 'expired' WHERE id = $1`, bookingID); err != nil {
			return result, err
		}
		if err = tx.Commit(ctx); err != nil {
			return result, err
		}
		return result, storage.ErrPaymentExpired
	}
	if outcome == "success" {
		result.Status = "succeeded"
	} else {
		result.Status = "failed"
	}
	err = tx.QueryRow(ctx, `INSERT INTO payments (booking_id, user_id, idempotency_key, amount_kopecks, status)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`, bookingID, userID, key, result.AmountKopecks, result.Status).Scan(&result.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return result, storage.ErrPaymentConflict
		}
		return result, err
	}
	newStatus := "active"
	if result.Status == "failed" {
		newStatus = "cancelled"
	}
	if _, err = tx.Exec(ctx, `UPDATE bookings SET status = $2 WHERE id = $1`, bookingID, newStatus); err != nil {
		return result, err
	}
	if err = tx.Commit(ctx); err != nil {
		return result, err
	}
	return result, nil
}

func (s *Storage) IssueQR(ctx context.Context, bookingID, userID string) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var owner, status string
	var allowed, paid bool
	err = tx.QueryRow(ctx, `SELECT b.user_id, b.status,
		NOT r.restricted OR EXISTS (SELECT 1 FROM room_access a WHERE a.room_id = r.id AND a.user_id = $2::uuid)
		, EXISTS (SELECT 1 FROM payments p WHERE p.booking_id = b.id AND p.status = 'succeeded')
		FROM bookings b JOIN slots sl ON sl.id = b.slot_id JOIN rooms r ON r.id = sl.room_id
		WHERE b.id = $1 AND r.coworking_id = $3 FOR UPDATE OF b`, bookingID, userID, coworkingID(ctx)).Scan(&owner, &status, &allowed, &paid)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", storage.ErrBookingNotExists
	}
	if err != nil {
		return "", err
	}
	if owner != userID || !allowed {
		return "", storage.ErrForbidden
	}
	if status != "active" || !paid {
		return "", storage.ErrInvalidPayment
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(buf)
	hash := sha256.Sum256([]byte(token))
	_, err = tx.Exec(ctx, `INSERT INTO booking_qr (booking_id, token_hash) VALUES ($1, $2)
		ON CONFLICT (booking_id) DO UPDATE SET token_hash = EXCLUDED.token_hash, issued_at = NOW()`, bookingID, hash[:])
	if err != nil {
		return "", err
	}
	if err = tx.Commit(ctx); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Storage) VerifyQR(ctx context.Context, token string, simulateArrival bool) (string, string, error) {
	hash := sha256.Sum256([]byte(token))
	var bookingID, roomID string
	var valid, inWindow bool
	err := s.pool.QueryRow(ctx, `SELECT b.id, sl.room_id,
		b.status = 'active' AND (NOT r.restricted OR EXISTS (SELECT 1 FROM room_access a WHERE a.room_id = r.id AND a.user_id = b.user_id)),
		NOW() >= sl.time_from - INTERVAL '10 minutes' AND NOW() < sl.time_to
		FROM booking_qr q JOIN bookings b ON b.id = q.booking_id
		JOIN slots sl ON sl.id = b.slot_id JOIN rooms r ON r.id = sl.room_id
		WHERE q.token_hash = $1 AND r.coworking_id = $2`, hash[:], coworkingID(ctx)).Scan(&bookingID, &roomID, &valid, &inWindow)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", storage.ErrInvalidQR
	}
	if err != nil {
		return "", "", err
	}
	if !valid {
		return "", "", storage.ErrForbidden
	}
	if !simulateArrival && !inWindow {
		return "", "", storage.ErrAccessOutsideWindow
	}
	return bookingID, roomID, nil
}
