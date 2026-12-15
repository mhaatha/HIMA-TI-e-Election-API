package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/config"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/controller"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/database"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/repository"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/router"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/service"
)

func main() {
	// Config initialization
	cfg, err := config.NewConfig()
	if err != nil {
		slog.Error("error while loading config", "error", err)
		os.Exit(1)
	}

	// Log initialization
	config.LogInit(cfg, os.Stderr)

	// Validator init
	config.ValidatorInit()

	// DB Init
	dbPool, err := database.ConnectDB(cfg)
	if err != nil {
		slog.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}

	r := chi.NewRouter()

	// User Routes
	userRepository := repository.NewUserRepository()
	votingAccessRepository := repository.NewVotingAccessRepository()
	userService := service.NewUserService(userRepository, votingAccessRepository, cfg, dbPool, config.Validate)
	userController := controller.NewUserController(userService)

	// Auth Routes
	authRepository := repository.NewAuthRepository()
	authService := service.NewAuthService(authRepository, userService, dbPool, config.Validate)
	authController := controller.NewAuthController(authService)

	// Upload Routes
	uploadRepository := repository.NewUploadRepository()
	uploadService := service.NewUploadService(uploadRepository, cfg, dbPool, config.Validate)
	uploadController := controller.NewUploadController(uploadService)

	// Download Routes
	downloadRepository := repository.NewDownloadRepository()
	downloadService := service.NewDownloadService(downloadRepository, cfg, dbPool, config.Validate)
	downloadController := controller.NewDownloadController(downloadService)

	// Vote Routes
	voteRepository := repository.NewVoteRepository()
	voteService := service.NewVoteService(voteRepository, votingAccessRepository, authRepository, userService, dbPool, config.Validate)
	voteController := controller.NewVoteController(voteService, dbPool)

	// Candidate Routes
	candidateRepository := repository.NewCandidateRepository()
	candidateService := service.NewCandidateService(candidateRepository, cfg, voteService, dbPool, config.Validate)
	candidateController := controller.NewCandidateController(candidateService)

	r.Use(middleware.RequestID)                 // sets a request ID on the context
	r.Use(middleware.Logger)                    // logs method, path, status and duration
	r.Use(middleware.Recoverer)                 // turns panics into a 500 response
	r.Use(middleware.Timeout(10 * time.Second)) // cancels the request context after 10s

	// Router registration
	router.UserRouter(r, userController, authService)
	router.AuthRouter(r, authController, authService)
	router.UploadRouter(r, uploadController, authService)
	router.DownloadRouter(r, downloadController, authService)
	router.CandidateRouter(r, candidateController, authService)
	router.VoteRouter(r, voteController, authService)

	server := http.Server{
		Addr:    net.JoinHostPort("", strconv.Itoa(cfg.ServerPort)),
		Handler: r,
	}

	// Server goroutine
	serverErr := make(chan error, 1)
	go func() {
		slog.Info("starting server on :" + strconv.Itoa(cfg.ServerPort))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Block until it receives SIGINT or SIGTERM
	select {
	case err := <-serverErr:
		slog.Error("HTTP server error", "err", err)
		os.Exit(1)
	case <-ctx.Done():
		slog.Info("signal received, begin graceful shutdown")
	}

	// Shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("incomplete shutdown", "err", err)
		server.Close()
	}

	// Close services connection
	dbPool.Close()
	slog.Info("graceful shutdown success")
}
