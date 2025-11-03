package dto

import "time"

type CreateEvent struct {
	Title      string    `json:"title" validate:"required,min=3,max=100"`
	EventTime  time.Time `json:"event_time" validate:"required"`
	Capacity   int       `json:"capacity" validate:"required,gt=0,lte=10000"`
	BookingTTL string    `json:"booking_ttl" validate:"omitempty"`
}

type GetEvent struct {
	Title         string    `json:"title"`
	EventTime     time.Time `json:"event_time"`
	Capacity      int       `json:"capacity"`
	ReservedCount int       `json:"reserved_count"`
}

type Events struct {
	Events []GetEvent `json:"events"`
}
