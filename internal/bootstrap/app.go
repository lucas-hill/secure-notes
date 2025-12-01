package bootstrap

import (
	"log"

	"github.com/lucas-hill/notes-app/internal/config"
)

type Application struct {
	Router *Server
}

func NewApplication() (*Application, error) {
	cfg := config.Load()

	container, err := BuildContainer(cfg)
	if err != nil {
		return nil, err
	}

	router := NewServer(container, cfg)
	return &Application{
		Router: router,
	}, nil
}

func (a *Application) Start() error {
	log.Printf("Starting server on port %d...", a.Router.Port)
	if err := a.Router.Start(); err != nil {
		return err
	}

	return nil
}
