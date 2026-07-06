package main

import (
	"context"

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

	client := client.NewClient(log)

	queue, err := service.NewQueue("./queue.json")
	if err != nil {
		log.Error().Err(err).Msg("")
	}

	service := service.NewService(client, queue, log)

	server := server.NewServer(service, log, serverConfig)
	if err := server.Start(ctx); err != nil {
		log.Error().Err(err).Msg("Failed to start server")
	}
}
