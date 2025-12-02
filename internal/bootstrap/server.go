package bootstrap

import (
	"fmt"
	"log"
	"net/http"
)

type Server struct {
	Router http.Handler
	Port   int
}

func NewServer(router http.Handler, port int) *Server {
	return &Server{
		Router: router,
		Port:   port,
	}
}

func (s *Server) Start() error {
	log.Printf("Starting server on port %d...", s.Port)
	return http.ListenAndServe(fmt.Sprintf(":%d", s.Port), s.Router)
}
