package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-146/internal/service"
	"net/http"
)

type Server struct {
	runtime *service.Runtime
	plant   *service.Plant
	router  chi.Router
}

func NewServer() *Server {
	plant := service.NewPlant("data")
	_ = plant.Restore()
	s := &Server{runtime: service.NewRuntime("baseline"), plant: plant, router: chi.NewRouter()}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.router }
