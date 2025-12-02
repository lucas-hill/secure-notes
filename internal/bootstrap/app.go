package bootstrap

import (
	"github.com/lucas-hill/notes-app/internal/config"
	appHttp "github.com/lucas-hill/notes-app/internal/http"
	"github.com/lucas-hill/notes-app/internal/http/handlers"
)

type Application struct {
	Server *Server
}

func NewApplication() (*Application, error) {
	cfg := config.Load()

	container, err := BuildContainer(cfg)
	if err != nil {
		return nil, err
	}

	healthHandler := handlers.NewHealthHandler(container.DB)

	routeDeps := appHttp.RouteDeps{
		Health: healthHandler,
	}
	router := appHttp.NewRouter(routeDeps)

	server := NewServer(router, cfg.AppPort)

	return &Application{
		Server: server,
	}, nil
}
