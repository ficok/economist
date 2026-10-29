package main

import (
	"api/internal/database"
	"api/internal/person"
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

	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		r.Mount("/persons", personHandler.Routes())
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}

	log.Println("API listening on port :8080")
}
