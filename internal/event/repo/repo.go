package repo

import "errors"

var (
	ErrEventNotFound = errors.New("event not found")
	ErrEventFull     = errors.New("all seats are booked")
)

var (
	ErrBookingNotFound  = errors.New("booking not found")
	ErrBookingConfirmed = errors.New("booking already confirmed")
)
