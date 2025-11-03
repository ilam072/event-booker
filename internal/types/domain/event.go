package domain

import "time"

type Event struct {
	ID            int
	Title         string
	EventTime     time.Time
	Capacity      int
	ReservedCount int
	BookingTTL    time.Duration
	CreatedAt     time.Time
}
