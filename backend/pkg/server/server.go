package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/yaroslavlikh/code-agent/backend/pkg/logger"
	"github.com/yaroslavlikh/code-agent/backend/pkg/service"
)

// Server представляет HTTP-сервер бэкенда, отвечающий за маршрутизацию и обработку API-запросов.
type Server struct {
	router  *mux.Router
	log     *logger.Logger
	config  *Config
	service *service.Service
}

func NewServer(service *service.Service, logger *logger.Logger, config *Config) *Server {
	router := mux.NewRouter()

	return &Server{
		router:  router,
		service: service,
		config:  config,
		log:     logger,
	}
}

func (s *Server) Start(ctx context.Context) {
	s.configureRouter(ctx)

	s.log.Info().Msg("Starting server...")
	server := http.Server{
		Addr:    s.config.Bindaddr,
		Handler: s.router,
	}

	go func() {
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			s.log.Error().Err(err).Msg("")
			panic(err)
		}
	}()

	<-ctx.Done()
	s.log.Info().Msg("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		s.log.Error().Err(err).Msg("Server shutdown failed")
	}
}

func (s *Server) configureRouter(ctx context.Context) {
	s.router.HandleFunc("/", s.handleRoot())

	s.router.HandleFunc("/q", s.handleQuestion(ctx)).Methods("POST")
	s.router.HandleFunc("/result/{req_id}", s.handleResult()).Methods("GET")
	s.router.HandleFunc("/result/{req_id}", s.handleResultConfirm()).Methods("POST")

	s.router.HandleFunc("/update/{req_id}", s.handleUpdate()).Methods("POST")
}

func (s *Server) handleRoot() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World")
	}
}

func (s *Server) handleQuestion(ctx context.Context) http.HandlerFunc {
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

		request_id, err := s.service.ProcessQuestion(ctx, req.Message, req.WorkspaceRoot, req.SelectedFile, req.Metadata)
		if err != nil {
			s.log.Error().Err(err).Msg("Failed to start question processing")
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(
			map[string]string{
				"request_id": request_id,
				"status":     "accepted",
			},
		)
	}
}

func (s *Server) handleResult() http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		req_id := vars["req_id"]

		res, err := s.service.ResultQuestion(req_id)
		if err != nil {
			s.log.Error().Err(err).Msg("reqult request")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(
				map[string]string{
					"status": "not ready",
				},
			)
			return
		}

		w.WriteHeader(http.StatusOK)
		err = json.NewEncoder(w).Encode(res)
		if err != nil {
			s.log.Error().Err(err).Msgf("Error while encoding response")
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
}

func (s *Server) handleResultConfirm() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req service.ResultConfirmResponce
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&req); err != nil {
			s.log.Error().Err(err).Msg("Failed to decode confirm request")
			http.Error(w, "Invalid json: "+err.Error(), http.StatusBadRequest)
			return
		}

		if err := s.service.ConfirmResult(&req); err != nil {
			s.log.Error().Err(err).Msg("Failed to confirm result")
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(
			map[string]string{
				"status": "ok",
			},
		)
	}
}

func (s *Server) handleUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		req_id := vars["req_id"]

		var req service.UpdateRequest
		decoder := json.NewDecoder(r.Body)
		err := decoder.Decode(&req)

		s.log.Debug().Str("req_id", req_id).Str("explanation", req.Explanation).Msg("Received update")

		err = s.service.ProcessUpdate(req_id, &req)
		if err != nil {
			s.log.Error().Err(err).Msg("Failed to update from orchestrator")
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(
			map[string]string{
				"status": "ok",
			},
		)
	}
}
