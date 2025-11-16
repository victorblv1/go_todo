package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	_ "modernc.org/sqlite"

	"go-todo/backend/internal/handlers"
	"go-todo/backend/internal/repository"
)

func main() {
	dbPath := os.Getenv("SQLITE_PATH")
	if dbPath == "" {
		dbPath = "./data/app.db"
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	repo := repository.NewTodoRepository(db)
	h := handlers.NewTodoHandler(repo)

	r := chi.NewRouter()
	r.Mount("/api/todos", h.Routes())

	log.Println("API listening on :8081")
	http.ListenAndServe(":8081", r)