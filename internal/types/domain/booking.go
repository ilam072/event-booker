package domain

import (
	"github.com/google/uuid"
	"time"
)

type BookingStatus string

const (
	StatusPending   BookingStatus = "pending"
	StatusConfirmed BookingStatus = "confirmed"
	StatusCancelled BookingStatus = "cancelled"
)

type Booking struct {
	ID        int
	EventId   int
	UserId    uuid.UUID
	Status    BookingStatus
	CreatedAt time.Time
	ExpiresAt time.Time
}
