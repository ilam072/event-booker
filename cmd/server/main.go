package main

import (
	"context"
	"event-booker/internal/config"
	eventrepo "event-booker/internal/event/repo/postgres"
	eventrest "event-booker/internal/event/rest"
	eventservice "event-booker/internal/event/service"
	"event-booker/internal/event/worker"
	"event-booker/internal/middlewares"
	"event-booker/internal/senders"
	userrepo "event-booker/internal/user/repo/postgres"
	userrest "event-booker/internal/user/rest"
	userservice "event-booker/internal/user/service"
	"event-booker/internal/validator"
	"event-booker/pkg/clients/email"
	"event-booker/pkg/db"
	"event-booker/pkg/jwt"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Initialize logger
	zlog.Init()

	// Context
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	// Initialize config
	cfg := config.MustLoad()

	// Connect to DB
	DB, err := db.OpenDB(cfg.DB)
	if err != nil {
		zlog.Logger.Fatal().Err(err).Msg("failed to connect to DB")
	}

	// Initialize token manager
	manager := jwt.NewManager([]byte(cfg.JWT.Secret))

	// Initialize validator
	v := validator.New()

	// Initialize user and event repositories
	userRepo := userrepo.New(DB)
	eventRepo := eventrepo.New(DB)

	// Initialize user and event services
	user := userservice.NewUser(userRepo, manager, cfg.JWT.TokenTTL)
	event := eventservice.NewEvent(eventRepo)

	// Initialize user and event handlers
	userHandler := userrest.NewUserHandler(user, v)
	eventHandler := eventrest.NewEventHandler(event, v)

	// Initialize Gin engine
	engine := ginext.New("")
	engine.Use(ginext.Logger())
	engine.Use(ginext.Recovery())
	engine.Use(middlewares.CORS())

	authGroup := engine.Group("/auth")
	authGroup.POST("sign-up", userHandler.SignUp)
	authGroup.POST("sign-in", userHandler.SignIn)

	apiGroup := engine.Group("/api", middlewares.Auth(manager))
	apiGroup.POST("/events", eventHandler.CreateEvent)
	apiGroup.POST("/events/:id/book", eventHandler.BookEvent)
	apiGroup.POST("/events/:id/confirm", eventHandler.ConfirmBooking)
	apiGroup.GET("/events/:id", eventHandler.GetEvent)
	apiGroup.GET("/events", eventHandler.GetAllEvents)

	// Initialize email client
	emailClient := email.New(cfg.SMTP.Host, cfg.SMTP.Port, cfg.SMTP.Username, cfg.SMTP.Password, cfg.SMTP.From)

	// Initialize notification senders
	notificationSenders := senders.New(emailClient)

	// Initialize cron worker
	jobs := worker.NewWorker(eventRepo, eventRepo, userRepo, notificationSenders)
	jobs.RegisterJobs()
	jobs.Start()

	// Initialize and start http server
	server := &http.Server{
		Addr:    cfg.Server.HTTPPort,
		Handler: engine,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil {
			zlog.Logger.Fatal().Err(err).Msg("failed to listen start http server")
		}
	}()

	<-ctx.Done()

	// Graceful shutdown
	withTimeout, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := server.Shutdown(withTimeout); err != nil {
		zlog.Logger.Error().Err(err).Msg("server shutdown failed")
	}

	if err := DB.Master.Close(); err != nil {
		zlog.Logger.Error().Err(err).Msg("failed to close master database")
	}

	jobs.Stop()
}
