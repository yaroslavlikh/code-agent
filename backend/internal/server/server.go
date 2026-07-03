package server

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/yaroslavlikh/code-agent/backend/internal/logger"
)

type Server struct {
	router *mux.Router
	log    *logger.Logger
	config *Config
}

func NewServer(logger *logger.Logger, config *Config) *Server {
	router := mux.NewRouter()

	return &Server{
		router: router,
		config: config,
		log:    logger,
	}
}

func (s *Server) Start() error {
	s.configureRouter()

	s.log.Info().Msg("Starting server...")
	return http.ListenAndServe(s.config.Bindaddr, s.router)
}

func (s *Server) configureRouter() {
	s.router.HandleFunc("/", s.handleRoot())
}

func (s *Server) handleRoot() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World")
	}
}
