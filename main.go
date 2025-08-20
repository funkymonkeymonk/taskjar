package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/mattn/go-sqlite3"

	"taskjar/api"
	"taskjar/repository"
)

func main() {
	// Get DB path from env or use default
	dbPath := os.Getenv("TASKJAR_DB_PATH")
	if dbPath == "" {
		dbPath = "taskjar.db"
	}

	// Open SQLite DB and run migrations
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("failed to open sqlite db: %v", err)
	}
	defer db.Close()
	if err := repository.Migrate(db); err != nil {
		log.Fatalf("failed to migrate db: %v", err)
	}

	// Create repository and API handler
	repo := repository.NewSQLiteTaskRepository(db)
	handler := &api.APIHandler{Repo: repo}

	// Set up chi router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	handler.RegisterRoutes(r)

	// Start HTTP server
	addr := ":8080"
	log.Printf("TaskJar API server listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
