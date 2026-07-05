package service

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/yaroslavlikh/code-agent/backend/internal/client"
	"github.com/yaroslavlikh/code-agent/backend/internal/logger"
)

type Service struct {
	log    *logger.Logger
	Client *client.Client
}

func NewService(client *client.Client, logger *logger.Logger) *Service {
	return &Service{
		Client: client,
		log:    logger,
	}
}

func (s *Service) ProcessQuestion(ctx context.Context, message, workspaceRoot, selectedFile string, metadata map[string]string) (string, error) {
	go func() {

		resp, err := s.Client.Post(ctx, "/q", nil)
		if err != nil {
			s.log.Error().Err(err).Msg("Failed to send Post request")
			return
		}
		defer resp.Body.Close()

		type Request struct {
			RequestID     string            `json:"request_id"`
			Message       string            `json:"message"`
			WorkspaceRoot string            `json:"workspace_root"`
			SelectedFile  string            `json:"selected_file"`
			Metadata      map[string]string `json:"metadata"`
		}

		req := Request{
			RequestID:     "req_test",
			Message:       message,
			WorkspaceRoot: workspaceRoot,
			SelectedFile:  selectedFile,
			Metadata:      metadata,
		}

		var buf bytes.Buffer
		encoder := json.NewEncoder(&buf)
		err = encoder.Encode(req)
		if err != nil {
			s.log.Error().Err(err).Msg("Failed to encode json")
			return
		}

		s.Client.Post(ctx, "/", &buf)
	}()

	return "req_test", nil
}

func (s *Service) ResultQuestion(request_id string) {

}
