package main

import (
	"github.com/yaroslavlikh/code-agent/backend/internal/logger"
	"github.com/yaroslavlikh/code-agent/backend/internal/server"
)

func main() {
	log := logger.NewLogger()
	log.Info().Msg("Logger initialized")

	serverConfig := &server.Config{
		Bindaddr: ":8080",
	}

	server := server.NewServer(log, serverConfig)
	if err := server.Start(); err != nil {
		log.Error().Err(err).Msg("Failed to start server")
	}
}
