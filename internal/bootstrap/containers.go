package bootstrap

import (
	"github.com/lucas-hill/notes-app/internal/config"
	"github.com/lucas-hill/notes-app/internal/persistence"
)

type Container struct {
	DB *persistence.Postgres
}

func BuildContainer(cfg *config.Config) (*Container, error) {
	db, err := persistence.NewPostgresConnection(cfg)
	if err != nil {
		return nil, err
	}

	return &Container{
		DB: db,
	}, nil
}
