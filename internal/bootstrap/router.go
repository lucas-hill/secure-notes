package bootstrap

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/lucas-hill/notes-app/internal/config"
)

type Server struct {
	Router *chi.Mux
	Port   int
}

func NewServer(container *Container, cfg *config.Config) *Server {
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	r.Get("/ready", func(w http.ResponseWriter, r *http.Request) {
		err := container.DB.Ping()
		if err != nil {
			http.Error(w, "database not ready", http.StatusServiceUnavailable)
			return
		}

		w.Write([]byte("Database Ready!"))
	})

	return &Server{
		Router: r,
		Port:   cfg.AppPort,
	}
}

func (s *Server) Start() error {
	return http.ListenAndServe(fmt.Sprintf(":%d", s.Port), s.Router)
}
