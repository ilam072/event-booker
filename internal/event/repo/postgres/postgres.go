package postgres

import (
	"context"
	"database/sql"
	"errors"
	"event-booker/internal/event/repo"
	"event-booker/internal/types/domain"
	"event-booker/pkg/errutils"
	"github.com/wb-go/wbf/dbpg"
	"time"
)

type EventRepo struct {
	db *dbpg.DB
}

func New(db *dbpg.DB) *EventRepo {
	return &EventRepo{db: db}
}

func (r *EventRepo) CreateEvent(ctx context.Context, event domain.Event) (int, error) {
	query := `
		INSERT INTO events (title, event_time, capacity, booking_ttl)
		VALUES ($1, $2, $3, $4)
		RETURNING id;
	`

	var id int
	if err := r.db.QueryRowContext(ctx, query,
		event.Title,
		event.EventTime,
		event.Capacity,
		int(event.BookingTTL.Seconds()),
	).Scan(&id); err != nil {
		return 0, errutils.Wrap("failed to create event", err)
	}

	return id, nil
}

func (r *EventRepo) GetEvent(ctx context.Context, ID int) (domain.Event, error) {
	query := `
		SELECT id, title, event_time, capacity, reserved_count, booking_ttl, created_at
		FROM events
		WHERE id = $1;
	`

	var event domain.Event
	var ttlSeconds int64
	err := r.db.QueryRowContext(ctx, query, ID).Scan(
		&event.ID,
		&event.Title,
		&event.EventTime,
		&event.Capacity,
		&event.ReservedCount,
		&ttlSeconds, // <- теперь сканируем в int64
		&event.CreatedAt,
	)

	event.BookingTTL = time.Duration(ttlSeconds) * time.Second

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Event{}, errutils.Wrap("failed to get event", repo.ErrEventNotFound)
		}
		return domain.Event{}, errutils.Wrap("failed to get event", err)
	}

	return event, nil
}

func (r *EventRepo) GetAllEvents(ctx context.Context) ([]domain.Event, error) {
	const query = `
		SELECT id, title, event_time, capacity, reserved_count, booking_ttl, created_at
		FROM events
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, errutils.Wrap("failed to get event", err)
	}
	defer rows.Close()

	var events []domain.Event

	for rows.Next() {
		var e domain.Event
		var ttlSeconds int64
		if err := rows.Scan(
			&e.ID,
			&e.Title,
			&e.EventTime,
			&e.Capacity,
			&e.ReservedCount,
			&ttlSeconds,
			&e.CreatedAt,
		); err != nil {
			return nil, errutils.Wrap("failed to scan", err)
		}
		e.BookingTTL = time.Duration(ttlSeconds) * time.Second
		events = append(events, e)
	}

	return events, nil
}

func (r *EventRepo) EventExists(ctx context.Context, ID int) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM events WHERE id = $1);`

	var exists bool
	if err := r.db.QueryRowContext(ctx, query, ID).Scan(&exists); err != nil {
		return false, errutils.Wrap("failed to check if event exists", err)
	}

	return exists, nil
}

func (r *EventRepo) CreateBooking(ctx context.Context, booking domain.Booking) (int, error) {
	tx, err := r.db.Master.BeginTx(ctx, nil)
	if err != nil {
		return 0, errutils.Wrap("failed to begin transaction", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	query := `
		UPDATE events
		SET reserved_count = reserved_count + 1 
		WHERE id = $1 AND reserved_count < capacity
	`

	res, err := tx.ExecContext(ctx, query, booking.EventId)
	if err != nil {
		return 0, errutils.Wrap("failed to update event", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return 0, errutils.Wrap("failed to get affected rows", err)
	}

	if rows == 0 {
		return 0, repo.ErrEventFull
	}

	query = `
		SELECT booking_ttl
		FROM events
		WHERE id = $1;
	`
	var ttl int
	if err := tx.QueryRowContext(ctx, query, booking.EventId).Scan(&ttl); err != nil {
		return 0, errutils.Wrap("failed to get event ttl", err)
	}

	expiresAt := time.Now().Add(time.Second * time.Duration(ttl))
	query = `
		INSERT INTO bookings (event_id, user_id, expires_at)
		SELECT e.id, $1 AS user_id, $2
		FROM events e
		WHERE e.id = $3
		RETURNING id;
	`

	var ID int
	if err := tx.QueryRowContext(ctx, query, booking.UserId, expiresAt, booking.EventId).Scan(&ID); err != nil {
		return 0, errutils.Wrap("failed to create booking", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, errutils.Wrap("failed to commit transaction", err)
	}

	return ID, nil
}

func (r *EventRepo) ConfirmBooking(ctx context.Context, booking domain.Booking) error {
	tx, err := r.db.Master.BeginTx(ctx, nil)
	if err != nil {
		return errutils.Wrap("failed to begin transaction", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	query := `
		SELECT status
		FROM bookings 
		WHERE id = $1 AND user_id = $2
		FOR UPDATE
	`

	var status domain.BookingStatus
	if err = tx.QueryRowContext(ctx, query, booking.ID, booking.UserId).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errutils.Wrap("failed to get booking status", repo.ErrBookingNotFound)
		}
		return errutils.Wrap("failed to get booking status", err)
	}

	if status == domain.StatusConfirmed {
		return repo.ErrBookingConfirmed
	}

	query = `
		UPDATE bookings
		SET status = 'confirmed'
		WHERE id = $1 AND status = 'pending'
	`

	if _, err := tx.ExecContext(ctx, query, booking.ID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errutils.Wrap("failed to confirm booking", repo.ErrBookingNotFound)
		}
		return errutils.Wrap("failed to confirm booking", err)
	}

	if err := tx.Commit(); err != nil {
		return errutils.Wrap("failed to commit transaction", err)
	}

	return nil
}

func (r *EventRepo) GetUnconfirmedExpiredBookings(ctx context.Context) ([]domain.Booking, error) {
	query := `
		SELECT id, event_id, user_id, status, created_at, expires_at
		FROM bookings
		WHERE expires_at < NOW() AND status = 'pending'
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, errutils.Wrap("failed to get expired bookings", err)
	}
	defer func() { _ = rows.Close() }()

	var bookings []domain.Booking
	for rows.Next() {
		var booking domain.Booking
		if err := rows.Scan(
			&booking.ID,
			&booking.EventId,
			&booking.UserId,
			&booking.Status,
			&booking.CreatedAt,
			&booking.ExpiresAt,
		); err != nil {
			return nil, errutils.Wrap("failed to scan booking", err)
		}

		bookings = append(bookings, booking)
	}

	return bookings, nil
}

func (r *EventRepo) CancelBooking(ctx context.Context, ID int) error {
	tx, err := r.db.Master.BeginTx(ctx, nil)
	if err != nil {
		return errutils.Wrap("failed to begin transaction", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	query := `
		UPDATE bookings
		SET status = 'cancelled'
		WHERE id = $1 AND status = 'pending'
		RETURNING event_id
	`
	var eventID int
	if err := tx.QueryRowContext(ctx, query, ID).Scan(&eventID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errutils.Wrap("failed to set booking status to cancelled", repo.ErrBookingNotFound)
		}
		return errutils.Wrap("failed to set booking status to cancelled", err)
	}

	query = `
		UPDATE events
		SET reserved_count = reserved_count - 1
		WHERE id = $1
	`
	if _, err := tx.ExecContext(ctx, query, eventID); err != nil {
		return errutils.Wrap("failed to update reserved count", err)
	}

	if err := tx.Commit(); err != nil {
		return errutils.Wrap("failed to commit transaction", err)
	}

	return nil
}

func (r *EventRepo) DeleteOldCancelledBookings(ctx context.Context) error {
	query := `
		DELETE FROM bookings
		WHERE status = 'cancelled' 
		  AND created_at < NOW() - INTERVAL '30 days'
	`

	if _, err := r.db.ExecContext(ctx, query); err != nil {
		return errutils.Wrap("failed to delete cancelled bookings", err)
	}

	return nil
}
