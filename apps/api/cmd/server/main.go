package main

import (
	"api/internal/auth"
	"api/internal/database"
	"api/internal/httpx"
	"api/internal/person"
	"api/internal/transaction"
	"api/internal/user"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := database.Open(ctx, databaseURL)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer pool.Close()

	hasher := auth.NewArgon2Hasher()

	personRepo := person.NewRepository(pool)
	personService := person.NewService(personRepo)
	personHandler := person.NewHandler(personService)

	transactionRepo := transaction.NewRepository(pool)
	transactionService := transaction.NewService(transactionRepo)
	transactionHandler := transaction.NewHandler(transactionService)

	userRepo := user.NewRepository(pool)
	userService := user.NewService(userRepo, hasher)
	userHandler := user.NewHandler(userService)

	tokenService, err := httpx.NewTokenService(os.Getenv("JWT_SECRET"))
	if err != nil {
		log.Fatal(err)
	}

	authService := auth.NewService(userRepo, *tokenService, hasher)
	authHandler := auth.NewHandler(*authService)

	r := chi.NewRouter()
	r.Post("/api/auth/login", authHandler.Login)
	r.Route("/api", func(r chi.Router) {
		r.Use(httpx.Middleware(tokenService))
		r.Mount("/persons", personHandler.Routes())
		r.Mount("/transactions", transactionHandler.Routes())
		r.Mount("/users", userHandler.Routes())
	})

	server := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Println("API listening on port :8080")
		serverErrors <- server.ListenAndServe()
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	case <-shutdown:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("shutdown API server: %v", err)
		}
	}
}
