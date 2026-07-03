package main

import "github.com/yaroslavlikh/code-agent/backend/internal/logger"

func main() {
	log := logger.NewLogger()
	log.Info().Msg("Hello, World")
}
