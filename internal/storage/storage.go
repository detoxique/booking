package storage

import "errors"

var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrUserNotExists      = errors.New("user not exists")
	ErrRoomNotExists      = errors.New("room not exists")
	ErrSlotNotExists      = errors.New("slot not exists")
	ErrSlotAlreadyBooked  = errors.New("slot already booked")
	ErrUserNotOwnBooking  = errors.New("user trying cancel someaone else's booking")
	ErrBookingNotExists   = errors.New("invalid booking")
)
