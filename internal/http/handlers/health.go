package handlers

import (
	"net/http"

	"github.com/lucas-hill/notes-app/internal/persistence"
)

type HealthHandler struct {
	DB *persistence.Postgres
}

func NewHealthHandler(db *persistence.Postgres) *HealthHandler {
	return &HealthHandler{
		DB: db,
	}
}

func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}

func (h *HealthHandler) DatabaseCheck(w http.ResponseWriter, r *http.Request) {
	if err := h.DB.Ping(); err != nil {
		http.Error(w, "database not ready", http.StatusServiceUnavailable)
		return
	}

	w.Write([]byte("Database Ready"))
}
