package main

import (
	"api/internal/auth"
	"api/internal/database"
	"api/internal/httpx"
	"api/internal/logging"
	"api/internal/person"
	"api/internal/transaction"
	"api/internal/user"
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
)

func main() {
	os.Exit(run())
}

func run() int {
	logger, output, err := logging.Open(os.Getenv("LOG_FORMAT"), os.Getenv("LOG_DIR"))
	if err != nil {
		slog.Error("initialize logging", "component", "server.logging", "error", err)
		return 1
	}
	slog.SetDefault(logger)
	defer func() {
		if err := output.Close(); err != nil {
			fmt.Fprintln(os.Stderr, "close log output:", err)
		}
	}()

	root := context.Background()
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		logging.Event(root, slog.LevelError, "server", "startup", "failed", slog.String("error_code", "missing_database_url"))
		return 1
	}

	ctx, cancel := context.WithTimeout(root, 5*time.Second)
	defer cancel()

	pool, err := database.Open(ctx, databaseURL)
	if err != nil {
		logging.Event(root, slog.LevelError, "server", "startup", "failed", slog.String("error_code", "database_unavailable"))
		return 1
	}
	defer pool.Close()

	hasher := auth.NewArgon2Hasher()

	personRepo := person.NewRepository(pool)
	personService := person.NewService(personRepo)
	personHandler := person.NewHandler(personService)

	transactionRepo := transaction.NewRepository(pool)
	transactionService := transaction.NewService(transactionRepo, transaction.NewFrankfurter())
	transactionHandler := transaction.NewHandler(transactionService)

	userRepo := user.NewRepository(pool)
	userService := user.NewService(userRepo, hasher)
	userHandler := user.NewHandler(userService)

	origin := os.Getenv("APP_ORIGIN")
	if origin == "" {
		origin = "http://localhost:5173"
	}
	requireOrigin, err := httpx.RequireOrigin(origin)
	if err != nil {
		logging.Event(root, slog.LevelError, "server", "startup", "failed", slog.String("error_code", "invalid_app_origin"))
		return 1
	}

	authService := auth.NewService(userRepo, auth.NewSessionRepository(pool), hasher)
	authHandler := auth.NewHandler(authService)

	r := chi.NewRouter()
	r.Use(httpx.AccessLog)
	r.Route("/api", func(r chi.Router) {
		r.Use(requireOrigin)
		r.Mount("/auth", authHandler.Routes())
		r.Group(func(r chi.Router) {
			r.Use(authHandler.RequireSession)
			r.Mount("/persons", personHandler.Routes())
			r.Mount("/transactions", transactionHandler.Routes())
			r.Mount("/users", userHandler.Routes())
		})
	})

	if webDir := os.Getenv("WEB_DIR"); webDir != "" {
		frontend, err := httpx.Frontend(webDir)
		if err != nil {
			logging.Event(root, slog.LevelError, "server", "startup", "failed",
				slog.String("error_code", "invalid_web_dir"), slog.Any("error", err))
			return 1
		}
		r.Handle("/*", frontend)
	}

	server := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(shutdown)

	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		logging.Event(root, slog.LevelError, "server", "listen", "failed", slog.Any("error", err))
		return 1
	}
	logging.Event(root, slog.LevelInfo, "server", "listen", "ok", slog.String("address", listener.Addr().String()))

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()

	select {
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			logging.Event(root, slog.LevelError, "server", "serve", "failed", slog.Any("error", err))
			return 1
		}
	case sig := <-shutdown:
		logging.Event(root, slog.LevelInfo, "server", "shutdown", "started", slog.String("signal", sig.String()))
		ctx, cancel := context.WithTimeout(root, 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			logging.Event(root, slog.LevelError, "server", "shutdown", "failed", slog.Any("error", err))
			_ = server.Close()
			return 1
		}
		logging.Event(root, slog.LevelInfo, "server", "shutdown", "ok")
	}
	return 0
}
