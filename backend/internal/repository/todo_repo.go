package repository

import (
	"database/sql"
	"go-todo/backend/internal/models"
)

type TodoRepository struct {
	db *sql.DB
}

func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{db: db}
}

func (r *TodoRepository) All() ([]models.Todo, error) {
	rows, err := r.db.Query("SELECT id, title, completed FROM todos")
	if err != nil {
		return nil, err
	}

	var todos []models.Todo
	for rows.Next() {
		var t models.Todo
		rows.Scan(&t.ID, &t.Text, &t.Completed)
		todos = append(todos, t)
	}
	return todos, nil
}
