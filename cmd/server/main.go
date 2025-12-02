package main

import (
	"log"

	"github.com/lucas-hill/notes-app/internal/bootstrap"
)

func main() {
	app, err := bootstrap.NewApplication()
	if err != nil {
		log.Fatal(err)
	}

	err = app.Server.Start()
	if err != nil {
		log.Fatal(err)
	}
}
