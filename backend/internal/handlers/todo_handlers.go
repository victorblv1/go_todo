package handlers

import (
	"encoding/json"
	"net/http"

	"my-app/backend/internal/repository"

	"github.com/go-chi/chi/v5"
)

type TodoHandlers struct {
	repo *repository.TodoRepository
}

func NewTodoHandlers(r *repository.TodoRepository) *TodoHandlers {
	return &TodoHandlers{repo: r}
}

func (h *TodoHandlers) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.getAll)
	return r
}

func (h *TodoHandlers) getAll(w http.ResponseWriter, r *http.Request) {
	todos, err := h.repo.All()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(todos)
}
