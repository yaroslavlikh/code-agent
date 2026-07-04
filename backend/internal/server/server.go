package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/yaroslavlikh/code-agent/backend/internal/client"
	"github.com/yaroslavlikh/code-agent/backend/internal/logger"
)

type Server struct {
	router *mux.Router
	log    *logger.Logger
	config *Config
	client *client.Client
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
	s.router.HandleFunc("/q", s.handleQuestion())
}

func (s *Server) handleRoot() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World")
	}
}

func (s *Server) handleQuestion() http.HandlerFunc {
	// Потестить
	// curl.exe -X POST -d '{
	//    \"message\": \"Объясни, что делает файл src/parser.py\",
	//    \"workspace_root\": \"/Users/user/project\",
	//    \"selected_file\": null,
	//    \"metadata\": {
	//      \"source\": \"vscode_chat\"
	//    }
	//  }' http://localhost:8080/q

	type Request struct {
		Message       string            `json:"message"`
		WorkspaceRoot string            `json:"workspace_root"`
		SelectedFile  string            `json:"selected_file"`
		Metadata      map[string]string `json:"metadata"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		decoder := json.NewDecoder(r.Body)
		var req Request
		if err := decoder.Decode(&req); err != nil {
			s.log.Error().Err(err).Msg("Failed to decode request")
			http.Error(w, "Invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}

		s.log.Debug().Str("question", req.Message).Str("workspace_root", req.WorkspaceRoot).Str("selected_file", req.SelectedFile).Any("metadata", req.Metadata).Msg("Received question")

		w.WriteHeader(http.StatusContinue)
		json.NewEncoder(w).Encode(
			map[string]string{
				"request_id": "id",
				"status":     "accepted",
			},
		)
		if flush, ok := w.(http.Flusher); ok {
			flush.Flush()
		}

		time.Sleep(5 * time.Second) // ну типо он здесь чет делает, ну а хули

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(
			map[string]string{
				"startus": "ok",
			},
		)
	}
}
