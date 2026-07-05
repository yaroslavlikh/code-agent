package main

import (
	"github.com/yaroslavlikh/code-agent/backend/internal/logger"
	"github.com/yaroslavlikh/code-agent/backend/internal/service"
)

func main() {
	// ctx := context.Background()

	log := logger.NewLogger()
	log.Info().Msg("Logger initialized")
	queue, err := service.NewQueue("./queue.json")
	if err != nil {
		log.Error().Err(err).Msg("")
	}

	req_id, err := queue.Add()
	if err != nil {
		log.Error().Err(err).Msg("")
	}
	log.Info().Msgf("Question added\treq_id:%s", req_id)

	status, err := queue.Check("req_2")
	if err != nil {
		log.Error().Err(err).Msg("")
	}
	log.Info().Msgf("req_id:%s status:%s", "req_2", status)

	err = queue.Set("req_2", "done")
	if err != nil {
		log.Error().Err(err).Msg("")
	}

	// serverConfig := &server.Config{
	// 	Bindaddr: ":8000",
	// }

	// var buf bytes.Buffer
	// err := json.NewEncoder(&buf).Encode(map[string]interface{}{
	// 	"request_id":     "req_001",
	// 	"message":        "Объясни, что делает файл src/parser.py",
	// 	"workspace_root": "/Users/user/project",
	// 	"selected_file":  nil,
	// 	"metadata": map[string]string{
	// 		"source": "vscode_chat",
	// 	},
	// })
	// if err != nil {
	// 	log.Error().Err(err).Msg("Failed to encode JSON")
	// 	panic(err)
	// }
	// client := client.NewClient(log)

	// service := service.NewService(client, log)

	// server := server.NewServer(service, log, serverConfig)
	// if err := server.Start(ctx); err != nil {
	// 	log.Error().Err(err).Msg("Failed to start server")
	// }
}
