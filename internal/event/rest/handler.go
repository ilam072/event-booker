package rest

import (
	"context"
	"errors"
	"event-booker/internal/response"
	"event-booker/internal/types/domain"
	"event-booker/internal/types/dto"
	"fmt"
	"github.com/google/uuid"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
	"net/http"
	"strconv"
	"time"
)

type Event interface {
	CreateEvent(ctx context.Context, event dto.CreateEvent) (int, error)
	GetEvent(ctx context.Context, ID int) (dto.GetEvent, error)
	GetAllEvents(ctx context.Context) (dto.Events, error)
	BookEvent(ctx context.Context, eventID int, userID uuid.UUID) (int, error)
	ConfirmBooking(ctx context.Context, bookingID int, userID uuid.UUID) error
}

type Validator interface {
	Validate(i interface{}) error
}

type EventHandler struct {
	event     Event
	validator Validator
}

func NewEventHandler(event Event, validator Validator) *EventHandler {
	return &EventHandler{event: event, validator: validator}
}

func (h *EventHandler) CreateEvent(c *ginext.Context) {
	var event dto.CreateEvent
	if err := c.BindJSON(&event); err != nil {
		zlog.Logger.Error().Err(err).Msg("failed to bind")
		response.Error("invalid request body").WriteJSON(c, http.StatusBadRequest)
		return
	}

	if err := h.validator.Validate(event); err != nil {
		response.Error(fmt.Sprintf("validation error: %s", err.Error())).WriteJSON(c, http.StatusBadRequest)
		return
	}

	now := time.Now().UTC()
	if event.EventTime.IsZero() || !event.EventTime.UTC().After(now) {
		response.Error("event_time must be in the future, format RFC3339 (e.g. 2025-11-02T15:00:00Z)").WriteJSON(c, http.StatusBadRequest)
		return
	}

	ID, err := h.event.CreateEvent(c.Request.Context(), event)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidTTL) {
			response.Error("invalid booking_ttl format, example: '30m', '1h', '45s'").WriteJSON(c, http.StatusBadRequest)
			return
		}
		zlog.Logger.Error().Err(err).Msg("failed to create event")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusCreated, ginext.H{"event_id": ID})
}

func (h *EventHandler) GetEvent(c *ginext.Context) {
	ID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error("invalid event id").WriteJSON(c, http.StatusBadRequest)
		return
	}

	event, err := h.event.GetEvent(c.Request.Context(), ID)
	if err != nil {
		if errors.Is(err, domain.ErrEventNotFound) {
			response.Error("event not found").WriteJSON(c, http.StatusNotFound)
			return
		}
		zlog.Logger.Error().Err(err).Int("event_id", ID).Msg("failed to get event")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Success(event).WriteJSON(c, http.StatusOK)
}

func (h *EventHandler) GetAllEvents(c *ginext.Context) {
	events, err := h.event.GetAllEvents(c.Request.Context())
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("failed to get event")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusCreated, events)
}

func (h *EventHandler) BookEvent(c *ginext.Context) {
	ID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error("invalid event id").WriteJSON(c, http.StatusBadRequest)
		return
	}

	userID, ok := c.Get("user_id")
	if !ok {
		response.Error("missing user_id in token").WriteJSON(c, http.StatusUnauthorized)
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		zlog.Logger.Warn().Interface("user_id", userID).Msg("ЧТО ЭТО!?")
		response.Error("user_id must be uuid format").WriteJSON(c, http.StatusUnauthorized)
		return
	}

	bookingID, err := h.event.BookEvent(c.Request.Context(), ID, userUUID)
	if err != nil {
		if errors.Is(err, domain.ErrEventNotFound) {
			response.Error("event not found").WriteJSON(c, http.StatusNotFound)
			return
		}
		if errors.Is(err, domain.ErrEventFull) {
			response.Error("event is fully booked").WriteJSON(c, http.StatusConflict)
			return
		}
		zlog.Logger.Error().Err(err).Int("event_id", ID).Msg("failed to book event")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	response.Raw(c, http.StatusCreated, ginext.H{"booking_id": bookingID})
}

func (h *EventHandler) ConfirmBooking(c *ginext.Context) {
	bookingID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.Error("invalid booking id").WriteJSON(c, http.StatusBadRequest)
		return
	}

	userID, ok := c.Get("user_id")
	if !ok {
		response.Error("missing user_id in token").WriteJSON(c, http.StatusUnauthorized)
		return
	}

	userUUID, err := uuid.Parse(userID.(string))
	if err != nil {
		zlog.Logger.Warn().Interface("user_id", userID).Msg("ЧТО ЭТО!?")
		response.Error("user_id must be uuid format").WriteJSON(c, http.StatusUnauthorized)
		return
	}

	err = h.event.ConfirmBooking(c.Request.Context(), bookingID, userUUID)
	if err != nil {
		if errors.Is(err, domain.ErrBookingNotFound) {
			response.Error("booking not found").WriteJSON(c, http.StatusNotFound)
			return
		}
		if errors.Is(err, domain.ErrBookingConfirmed) {
			response.Error("booking already confirmed").WriteJSON(c, http.StatusConflict)
			return
		}
		zlog.Logger.Error().Err(err).Int("booking_id", bookingID).Msg("failed to confirm booking")
		response.Error("internal server error, try again later").WriteJSON(c, http.StatusInternalServerError)
		return
	}

	c.Status(http.StatusOK)
}
