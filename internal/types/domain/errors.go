package domain

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserAlreadyExists  = errors.New("user already exists")
)

var (
	ErrEventNotFound = errors.New("event not found")
	ErrEventFull     = errors.New("all seats are booked")
)

var (
	ErrBookingNotFound  = errors.New("booking not found")
	ErrBookingConfirmed = errors.New("booking already confirmed")
	ErrInvalidTTL       = errors.New("invalid booking ttl")
)
