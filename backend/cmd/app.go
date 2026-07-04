package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"

	"github.com/yaroslavlikh/code-agent/backend/internal/client"
	"github.com/yaroslavlikh/code-agent/backend/internal/logger"
)

func main() {
	log := logger.NewLogger()
	log.Info().Msg("Logger initialized")

	// serverConfig := &server.Config{
	// 	Bindaddr: ":8080",
	// }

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
	resp, err := client.Post("/", &buf)
	if err != nil {
		log.Error().Err(err).Msg("Failed to send request")
		return
	}
	defer resp.Body.Close()
	io.Copy(os.Stdout, resp.Body)

	// server := server.NewServer(log, serverConfig)
	// if err := server.Start(); err != nil {
	// 	log.Error().Err(err).Msg("Failed to start server")
	// }
}
