package domain

import (
	"github.com/google/uuid"
	"time"
)

type BookingStatus string

const (
	StatusConfirmed BookingStatus = "confirmed"
)

type Booking struct {
	ID        int
	EventId   int
	UserId    uuid.UUID
	Status    BookingStatus
	CreatedAt time.Time
	ExpiresAt time.Time
}
