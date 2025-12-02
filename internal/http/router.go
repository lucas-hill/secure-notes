package http

import (
	"github.com/go-chi/chi/v5"
	"github.com/lucas-hill/notes-app/internal/http/handlers"
)

type RouteDeps struct {
	Health *handlers.HealthHandler
}

func NewRouter(deps RouteDeps) *chi.Mux {
	r := chi.NewRouter()

	r.Get("/health", deps.Health.HealthCheck)
	r.Get("/ready", deps.Health.DatabaseCheck)

	return r
}
