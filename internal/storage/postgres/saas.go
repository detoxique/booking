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
)

type Coworking struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Address     string `json:"address"`
	Plan        string `json:"plan"`
	Role        string `json:"role"`
}

type Member struct {
	UserID string `json:"userId"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

type Invitation struct {
	ID        string    `json:"id"`
	Role      string    `json:"role"`
	ExpiresAt time.Time `json:"expiresAt"`
	Accepted  bool      `json:"accepted"`
}

type SubscriptionPayment struct {
	ID            string `json:"id"`
	Plan          string `json:"plan"`
	Status        string `json:"status"`
	AmountKopecks int    `json:"amountKopecks"`
}

type Dashboard struct {
	Rooms          int   `json:"rooms"`
	Members        int   `json:"members"`
	ActiveBookings int   `json:"activeBookings"`
	RevenueKopecks int64 `json:"revenueKopecks"`
}

type CalendarSlot struct {
	ID       string    `json:"id"`
	RoomID   string    `json:"roomId"`
	RoomName string    `json:"roomName"`
	StartsAt time.Time `json:"startsAt"`
	EndsAt   time.Time `json:"endsAt"`
	Status   string    `json:"status"`
}

func (s *Storage) Calendar(ctx context.Context, coworkingID string, date time.Time) ([]CalendarSlot, error) {
	rows, err := s.pool.Query(ctx, `SELECT s.id, s.room_id, r.name, s.time_from, s.time_to,
		CASE WHEN b.status = 'active' THEN 'booked'
		WHEN b.status = 'pending_payment' AND b.payment_expires_at > NOW() THEN 'held'
		ELSE 'free' END AS status
		FROM slots s JOIN rooms r ON r.id = s.room_id
		LEFT JOIN bookings b ON b.slot_id = s.id AND b.status IN ('active', 'pending_payment')
		WHERE r.coworking_id = $1 AND s.time_from >= $2 AND s.time_from < $3
		ORDER BY r.name, s.time_from`, coworkingID, date, date.AddDate(0, 0, 1))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]CalendarSlot, 0)
	for rows.Next() {
		var item CalendarSlot
		if err := rows.Scan(&item.ID, &item.RoomID, &item.RoomName, &item.StartsAt, &item.EndsAt, &item.Status); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Storage) CreateCoworking(ctx context.Context, userID, name, description, address string) (Coworking, error) {
	var result Coworking
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)
	err = tx.QueryRow(ctx, `INSERT INTO coworkings (name, description, address)
		VALUES ($1, $2, $3) RETURNING id, name, description, address, plan`, name, description, address).
		Scan(&result.ID, &result.Name, &result.Description, &result.Address, &result.Plan)
	if err != nil {
		return result, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO memberships (coworking_id, user_id, role) VALUES ($1, $2, 'owner')`, result.ID, userID)
	if err != nil {
		return result, err
	}
	if err = tx.Commit(ctx); err != nil {
		return result, err
	}
	result.Role = "owner"
	return result, nil
}

func (s *Storage) MyCoworkings(ctx context.Context, userID string) ([]Coworking, error) {
	rows, err := s.pool.Query(ctx, `SELECT c.id, c.name, c.description, c.address, c.plan, m.role
		FROM coworkings c JOIN memberships m ON m.coworking_id = c.id WHERE m.user_id = $1 ORDER BY c.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Coworking, 0)
	for rows.Next() {
		var item Coworking
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Address, &item.Plan, &item.Role); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Storage) MembershipRole(ctx context.Context, coworkingID, userID string) (string, error) {
	var role string
	err := s.pool.QueryRow(ctx, `SELECT role FROM memberships WHERE coworking_id = $1 AND user_id = $2`, coworkingID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", storage.ErrForbidden
	}
	return role, err
}

func (s *Storage) CoworkingIDs(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT id FROM coworkings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Storage) Members(ctx context.Context, coworkingID string) ([]Member, error) {
	rows, err := s.pool.Query(ctx, `SELECT m.user_id, COALESCE(u.email, ''), m.role FROM memberships m
		LEFT JOIN users u ON u.id = m.user_id WHERE m.coworking_id = $1 ORDER BY m.joined_at`, coworkingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Member, 0)
	for rows.Next() {
		var item Member
		if err := rows.Scan(&item.UserID, &item.Email, &item.Role); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Storage) CreateInvitation(ctx context.Context, coworkingID, creatorID, role string) (Invitation, string, error) {
	var item Invitation
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return item, "", err
	}
	token := base64.RawURLEncoding.EncodeToString(buf)
	hash := sha256.Sum256([]byte(token))
	err := s.pool.QueryRow(ctx, `INSERT INTO invitations (coworking_id, token_hash, role, expires_at, created_by)
		VALUES ($1, $2, $3, NOW() + INTERVAL '7 days', $4) RETURNING id, role, expires_at`, coworkingID, hash[:], role, creatorID).
		Scan(&item.ID, &item.Role, &item.ExpiresAt)
	return item, token, err
}

func (s *Storage) Invitations(ctx context.Context, coworkingID string) ([]Invitation, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, role, expires_at, accepted_by IS NOT NULL FROM invitations
		WHERE coworking_id = $1 ORDER BY created_at DESC LIMIT 50`, coworkingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Invitation, 0)
	for rows.Next() {
		var item Invitation
		if err := rows.Scan(&item.ID, &item.Role, &item.ExpiresAt, &item.Accepted); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Storage) AcceptInvitation(ctx context.Context, userID, token string) (string, error) {
	hash := sha256.Sum256([]byte(token))
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	var coworkingID, role string
	var expires time.Time
	var accepted *string
	err = tx.QueryRow(ctx, `SELECT coworking_id, role, expires_at, accepted_by FROM invitations WHERE token_hash = $1 FOR UPDATE`, hash[:]).Scan(&coworkingID, &role, &expires, &accepted)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", storage.ErrInvalidQR
	}
	if err != nil {
		return "", err
	}
	if accepted != nil || !expires.After(time.Now().UTC()) {
		return "", storage.ErrInvalidPayment
	}
	if role == "admin" {
		var plan string
		if err := tx.QueryRow(ctx, `SELECT plan FROM coworkings WHERE id = $1 FOR UPDATE`, coworkingID).Scan(&plan); err != nil {
			return "", err
		}
		limit := 1
		if plan == "starter" {
			limit = 3
		}
		if plan == "pro" {
			limit = 10
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM memberships WHERE coworking_id = $1 AND role = 'admin'`, coworkingID).Scan(&count); err != nil {
			return "", err
		}
		if count >= limit {
			return "", storage.ErrPlanLimit
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO memberships (coworking_id, user_id, role) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, coworkingID, userID, role)
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(ctx, `UPDATE invitations SET accepted_by = $2 WHERE token_hash = $1`, hash[:], userID)
	if err != nil {
		return "", err
	}
	if err = tx.Commit(ctx); err != nil {
		return "", err
	}
	return coworkingID, nil
}

func (s *Storage) SetRoomPrice(ctx context.Context, roomID string, price int) error {
	ct, err := s.pool.Exec(ctx, `UPDATE rooms SET price_kopecks = $3 WHERE id = $1 AND coworking_id = $2`, roomID, coworkingID(ctx), price)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return storage.ErrRoomNotExists
	}
	return nil
}

func (s *Storage) PaySubscription(ctx context.Context, coworkingID, userID, key, plan, outcome string) (SubscriptionPayment, error) {
	result := SubscriptionPayment{Plan: plan}
	if plan == "starter" {
		result.AmountKopecks = 299000
	} else {
		result.AmountKopecks = 799000
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)
	var current string
	if err := tx.QueryRow(ctx, `SELECT plan FROM coworkings WHERE id = $1 FOR UPDATE`, coworkingID).Scan(&current); err != nil {
		return result, err
	}
	err = tx.QueryRow(ctx, `SELECT id, plan, status, amount_kopecks FROM subscription_payments WHERE coworking_id = $1 AND idempotency_key = $2`, coworkingID, key).
		Scan(&result.ID, &result.Plan, &result.Status, &result.AmountKopecks)
	if err == nil {
		return result, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return result, err
	}
	if outcome == "success" {
		result.Status = "succeeded"
	} else {
		result.Status = "failed"
	}
	err = tx.QueryRow(ctx, `INSERT INTO subscription_payments (coworking_id, user_id, plan, amount_kopecks, status, idempotency_key)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`, coworkingID, userID, plan, result.AmountKopecks, result.Status, key).Scan(&result.ID)
	if err != nil {
		return result, err
	}
	if result.Status == "succeeded" {
		if _, err := tx.Exec(ctx, `UPDATE coworkings SET plan = $2 WHERE id = $1`, coworkingID, plan); err != nil {
			return result, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return result, err
	}
	return result, nil
}

func (s *Storage) SubscriptionPayments(ctx context.Context, coworkingID string) ([]SubscriptionPayment, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, plan, status, amount_kopecks FROM subscription_payments WHERE coworking_id = $1 ORDER BY created_at DESC LIMIT 50`, coworkingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]SubscriptionPayment, 0)
	for rows.Next() {
		var item SubscriptionPayment
		if err := rows.Scan(&item.ID, &item.Plan, &item.Status, &item.AmountKopecks); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Storage) Dashboard(ctx context.Context, coworkingID string) (Dashboard, error) {
	var result Dashboard
	err := s.pool.QueryRow(ctx, `SELECT
		(SELECT COUNT(*) FROM rooms WHERE coworking_id = $1),
		(SELECT COUNT(*) FROM memberships WHERE coworking_id = $1),
		(SELECT COUNT(*) FROM bookings b JOIN slots s ON s.id = b.slot_id JOIN rooms r ON r.id = s.room_id WHERE r.coworking_id = $1 AND b.status = 'active'),
		COALESCE((SELECT SUM(p.amount_kopecks) FROM payments p JOIN bookings b ON b.id = p.booking_id
		JOIN slots s ON s.id = b.slot_id JOIN rooms r ON r.id = s.room_id
		WHERE r.coworking_id = $1 AND p.status = 'succeeded'),0)`, coworkingID).
		Scan(&result.Rooms, &result.Members, &result.ActiveBookings, &result.RevenueKopecks)
	return result, err
}
