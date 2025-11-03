package worker

import (
	"context"
	"event-booker/internal/senders"
	"event-booker/internal/types/domain"
	"event-booker/pkg/errutils"
	"fmt"
	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"github.com/wb-go/wbf/zlog"
	"log"
	"time"
)

type BookingRepo interface {
	GetUnconfirmedExpiredBookings(ctx context.Context) ([]domain.Booking, error)
	CancelBooking(ctx context.Context, ID int) error
	DeleteOldCancelledBookings(ctx context.Context) error
}

type EventRepo interface {
	GetEvent(ctx context.Context, ID int) (domain.Event, error)
}

type UserRepo interface {
	GetUserByID(ctx context.Context, ID uuid.UUID) (domain.User, error)
}

type Worker struct {
	cron        *cron.Cron
	bookingRepo BookingRepo
	eventRepo   EventRepo
	userRepo    UserRepo
	senders     senders.NotificationSenders
}

func NewWorker(bookingRepo BookingRepo, eventRepo EventRepo, userRepo UserRepo, senders senders.NotificationSenders) *Worker {
	c := cron.New(cron.WithSeconds())
	return &Worker{cron: c, bookingRepo: bookingRepo, eventRepo: eventRepo, userRepo: userRepo, senders: senders}
}

func (w *Worker) RegisterJobs() {
	if _, err := w.cron.AddFunc("0 * * * * *", func() {
		zlog.Logger.Print("[JOB] Checking for expired bookings...\n")
		ctx := context.Background()
		if err := w.cancelExpiredBookings(ctx); err != nil {
			zlog.Logger.Error().Err(err).Msg("[JOB] cancelExpiredBookings failed")
		}
	}); err != nil {
		zlog.Logger.Error().Err(err).Msg("[JOB] Failed to add func...\n")
	} else {
		zlog.Logger.Print("[JOB] cancelExpiredBookings successfully registered...\n")
	}

	// пример другой задачи: раз в день в полночь очищать старые отменённые брони
	if _, err := w.cron.AddFunc("0 0 0 * * *", func() {
		log.Println("[JOB] Cleaning up cancelled bookings older than 30 days...")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := w.cleanupBookings(ctx); err != nil {
			zlog.Logger.Error().Err(err).Msg("[JOB] cleanupBookings failed")
		}
	}); err != nil {
		zlog.Logger.Error().Err(err).Msg("[JOB] Failed to add func...")
	} else {
		zlog.Logger.Print("[JOB] cleanupBookings successfully registered...")
	}
}

func (w *Worker) Start() {
	w.RegisterJobs()
	w.cron.Start()
	log.Println("[CRON] Worker started.")
}

func (w *Worker) Stop() {
	log.Println("[CRON] Stopping scheduler...")
	w.cron.Stop()
}

func (w *Worker) cancelExpiredBookings(ctx context.Context) error {
	const op = "worker.cancelExpiredBookings"
	bookings, err := w.bookingRepo.GetUnconfirmedExpiredBookings(ctx)
	if err != nil {
		zlog.Logger.Error().Err(err).Msg("failed to get expired bookings")
		return errutils.Wrap(op, err)
	}

	for _, booking := range bookings {
		if err := w.bookingRepo.CancelBooking(ctx, booking.ID); err != nil {
			zlog.Logger.Error().Err(err).Int("id", booking.ID).Msg("failed to cancel booking")
			continue
		}

		user, err := w.userRepo.GetUserByID(ctx, booking.UserId)
		if err != nil {
			zlog.Logger.Error().Err(err).Str("id", booking.UserId.String()).Msg("failed to get user by id")
			continue
		}

		event, err := w.eventRepo.GetEvent(ctx, booking.EventId)
		if err != nil {
			zlog.Logger.Error().Err(err).Int("id", booking.EventId).Msg("failed to get event by id")
			continue
		}
		message := fmt.Sprintf("We had to cancel your booking for \"%s\" because it wasn’t confirmed in time.", event.Title)
		if err := w.senders.ForChannel("email").Send(message, user.Email); err != nil {
			zlog.Logger.Error().Err(err).Int("booking_id", booking.ID).Str("recipient", user.Email).Msg("failed to sent notification")
		}
	}

	return nil
}

func (w *Worker) cleanupBookings(ctx context.Context) error {
	const op = "worker.cleanupBookings"
	if err := w.bookingRepo.DeleteOldCancelledBookings(ctx); err != nil {
		return errutils.Wrap(op, err)
	}
	return nil
}
