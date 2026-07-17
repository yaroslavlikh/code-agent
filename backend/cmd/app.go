package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/yaroslavlikh/code-agent/backend/pkg/client"
	"github.com/yaroslavlikh/code-agent/backend/pkg/logger"
	"github.com/yaroslavlikh/code-agent/backend/pkg/server"
	"github.com/yaroslavlikh/code-agent/backend/pkg/service"
)

func main() {
	ctx, _ := signal.NotifyContext(context.Background(), os.Interrupt)

	log := logger.NewLogger()
	log.Info().Msg("Logger initialized")

	serverConfig := &server.Config{
		Bindaddr: ":8000",
	}

	client := client.NewClient(&client.Config{
		BaseURL: "http://localhost:8080",
	}, log)

	queue, err := service.NewQueue("./queue.json")
	if err != nil {
		log.Error().Err(err).Msg("")
	}

	service := service.NewService(client, queue, log)

	server := server.NewServer(service, log, serverConfig)
	server.Start(ctx)

	log.Info().Msg("Stopped")
}
