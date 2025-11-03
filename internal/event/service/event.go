package service

import (
	"context"
	"errors"
	"event-booker/internal/event/repo"
	"event-booker/internal/types/domain"
	"event-booker/internal/types/dto"
	"event-booker/pkg/errutils"
	"github.com/google/uuid"
	"time"
)

type EventRepo interface {
	CreateEvent(ctx context.Context, event domain.Event) (int, error)
	GetEvent(ctx context.Context, ID int) (domain.Event, error)
	GetAllEvents(ctx context.Context) ([]domain.Event, error)
	EventExists(ctx context.Context, ID int) (bool, error)
	CreateBooking(ctx context.Context, booking domain.Booking) (int, error)
	ConfirmBooking(ctx context.Context, booking domain.Booking) error
}

type Event struct {
	repo EventRepo
}

func NewEvent(repo EventRepo) *Event {
	return &Event{repo: repo}
}

func (e *Event) CreateEvent(ctx context.Context, event dto.CreateEvent) (int, error) {
	const op = "service.event.Create"

	var ttl time.Duration
	if event.BookingTTL != "" {
		parsed, err := time.ParseDuration(event.BookingTTL)
		if err != nil {
			return 0, errutils.Wrap(op, domain.ErrInvalidTTL)
		}
		ttl = parsed
	} else {
		ttl = 60 * time.Minute
	}

	domainEvent := domain.Event{
		Title:      event.Title,
		EventTime:  event.EventTime,
		Capacity:   event.Capacity,
		BookingTTL: ttl,
	}

	ID, err := e.repo.CreateEvent(ctx, domainEvent)
	if err != nil {
		return 0, errutils.Wrap(op, err)
	}

	return ID, nil
}

func (e *Event) GetEvent(ctx context.Context, ID int) (dto.GetEvent, error) {
	const op = "service.event.Get"

	event, err := e.repo.GetEvent(ctx, ID)
	if err != nil {
		if errors.Is(err, repo.ErrEventNotFound) {
			return dto.GetEvent{}, errutils.Wrap(op, domain.ErrEventNotFound)
		}
		return dto.GetEvent{}, err
	}

	dtoEvent := dto.GetEvent{
		Title:         event.Title,
		EventTime:     event.EventTime,
		Capacity:      event.Capacity,
		ReservedCount: event.ReservedCount,
	}

	return dtoEvent, nil
}

func (e *Event) GetAllEvents(ctx context.Context) (dto.Events, error) {
	const op = "service.event.GetAllEvents"

	events, err := e.repo.GetAllEvents(ctx)
	if err != nil {
		return dto.Events{}, errutils.Wrap(op, err)
	}

	dtoEvents := dto.Events{}
	for _, e := range events {
		event := dto.GetEvent{
			Title:         e.Title,
			EventTime:     e.EventTime,
			Capacity:      e.Capacity,
			ReservedCount: e.ReservedCount,
		}

		dtoEvents.Events = append(dtoEvents.Events, event)
	}

	return dtoEvents, nil
}

func (e *Event) BookEvent(ctx context.Context, eventID int, userID uuid.UUID) (int, error) {
	const op = "service.event.Book"

	exists, err := e.repo.EventExists(ctx, eventID)
	if err != nil {
		return 0, errutils.Wrap(op, err)
	}

	if !exists {
		return 0, errutils.Wrap(op, domain.ErrEventNotFound)
	}

	domainBooking := domain.Booking{
		EventId: eventID,
		UserId:  userID,
	}

	ID, err := e.repo.CreateBooking(ctx, domainBooking)
	if err != nil {
		if errors.Is(err, repo.ErrEventFull) {
			return 0, errutils.Wrap(op, domain.ErrEventFull)
		}
		return 0, errutils.Wrap(op, err)
	}

	return ID, nil
}

func (e *Event) ConfirmBooking(ctx context.Context, bookingID int, userID uuid.UUID) error {
	const op = "service.event.ConfirmBooking"

	domainBooking := domain.Booking{
		ID:     bookingID,
		UserId: userID,
	}

	if err := e.repo.ConfirmBooking(ctx, domainBooking); err != nil {
		if errors.Is(err, repo.ErrBookingNotFound) {
			return errutils.Wrap(op, domain.ErrBookingNotFound)
		}
		if errors.Is(err, repo.ErrBookingConfirmed) {
			return errutils.Wrap(op, domain.ErrBookingConfirmed)
		}
		return errutils.Wrap(op, err)
	}

	return nil
}
