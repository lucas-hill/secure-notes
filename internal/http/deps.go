package http

import "github.com/lucas-hill/notes-app/internal/persistence"

type HandlerDeps struct {
	DB *persistence.Postgres
}
