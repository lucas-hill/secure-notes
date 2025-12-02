package bootstrap

import (
	"fmt"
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
	return http.ListenAndServe(fmt.Sprintf(":%d", s.Port), s.Router)
}
