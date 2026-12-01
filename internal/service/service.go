package service

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidDay         = errors.New("invalid day of week")
	ErrScheduleExists     = errors.New("schedule for this room already existss")
	ErrInvalidRoom        = errors.New("invalid room")
	ErrInvalidSlot        = errors.New("invalid slot")
	ErrBusySlot           = errors.New("slot already used")
	ErrUserNotOwnBooking  = errors.New("user trying cancel someaone else's booking")
	ErrInvalidBooking     = errors.New("invalid booking")
	ErrForbidden          = errors.New("room access denied")
	ErrPastSlot           = errors.New("slot is in the past")
)
