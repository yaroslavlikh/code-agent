package main

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/yaroslavlikh/code-agent/backend/internal/client"
	"github.com/yaroslavlikh/code-agent/backend/internal/logger"
	"github.com/yaroslavlikh/code-agent/backend/internal/server"
	"github.com/yaroslavlikh/code-agent/backend/internal/service"
)

func main() {
	ctx := context.Background()

	log := logger.NewLogger()
	log.Info().Msg("Logger initialized")

	serverConfig := &server.Config{
		Bindaddr: ":8000",
	}

	var buf bytes.Buffer
	err := json.NewEncoder(&buf).Encode(map[string]interface{}{
		"request_id":     "req_001",
		"message":        "Объясни, что делает файл src/parser.py",
		"workspace_root": "/Users/user/project",
		"selected_file":  nil,
		"metadata": map[string]string{
			"source": "vscode_chat",
		},
	})
	if err != nil {
		log.Error().Err(err).Msg("Failed to encode JSON")
		panic(err)
	}
	client := client.NewClient(log)

	service := service.NewService(client, log)

	server := server.NewServer(service, log, serverConfig)
	if err := server.Start(ctx); err != nil {
		log.Error().Err(err).Msg("Failed to start server")
	}
}
