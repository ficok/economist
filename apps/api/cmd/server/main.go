package main

import (
	"api/internal/database"
	"api/internal/person"
	"api/internal/user"
	"context"
	"log"
	"net/http"
	"os"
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

	personRepo := person.NewRepository(pool)
	personService := person.NewService(personRepo)
	personHandler := person.NewHandler(personService)

	userRepo := user.NewRepository(pool)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		r.Mount("/persons", personHandler.Routes())
		r.Mount("/users", userHandler.Routes())
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	log.Println("API listening on port :8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
