package main

import (
	"context"
	"os"
	"time"
	"fmt"
	"log"
	"net/http"
	"github.com/ficok/economist/apps/api/internal/database"
	"github.com/ficok/economist/apps/api/internal/person"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second,)
	defer cancel()

	pool, err := database.Open(ctx, databaseURL)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer pool.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status": "ok"}`)
	})
	personRepo := person.NewRepository(pool)
	personHandler := person.NewHandler(personRepo)
	mux.HandleFunc("GET /api/persons", personHandler.Search)
	mux.HandleFunc("POST /api/persons", personHandler.Add)
	mux.HandleFunc("DELETE /api/persons/{id}", personHandler.Delete)

	server := &http.Server{
		Addr:	":8080",
		Handler: mux,	
	}

	log.Println("API listening on port :8080")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}