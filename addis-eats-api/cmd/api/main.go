package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/amdi24/addis-eats-api/internal/menu"
)

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	// Create the dish store.
	dishStore := menu.NewMemoryStore()

	// Build the application.
	app := &application{
		logger: logger,
		dishes: dishStore,
	}

	// Read the server address from the environment.
	addr := os.Getenv("API_ADDR")

	if addr == "" {
		addr = ":8080"
	}

	// Configure the HTTP server.
	srv := &http.Server{
		Addr:         addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	logger.Printf("starting server on %s", addr)

	err := srv.ListenAndServe()

	if err != nil && err != http.ErrServerClosed {
		logger.Fatal(err)
	}
}
