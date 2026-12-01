package storage

import "errors"

var (
	ErrEmailAlreadyExists  = errors.New("email already exists")
	ErrUserNotExists       = errors.New("user not exists")
	ErrRoomNotExists       = errors.New("room not exists")
	ErrSlotNotExists       = errors.New("slot not exists")
	ErrSlotAlreadyBooked   = errors.New("slot already booked")
	ErrUserNotOwnBooking   = errors.New("user trying cancel someaone else's booking")
	ErrBookingNotExists    = errors.New("invalid booking")
	ErrForbidden           = errors.New("access denied")
	ErrPaymentExpired      = errors.New("payment expired")
	ErrPaymentConflict     = errors.New("idempotency key already used")
	ErrInvalidPayment      = errors.New("invalid payment")
	ErrInvalidQR           = errors.New("invalid qr token")
	ErrAccessOutsideWindow = errors.New("access is available from 10 minutes before the booking until its end")
	ErrPastSlot            = errors.New("slot is in the past")
	ErrPlanLimit           = errors.New("plan limit reached")
)
