package main

import (
	"context"

	"github.com/Amirhan0/mentoring-backend/config"
	"github.com/Amirhan0/mentoring-backend/internal/app"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/logger"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/otel"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		log.Fatal().Err(err).Msg("config.New")
	}

	logger.Init(cfg.Logger)

	ctx := context.Background()

	err = otel.Init(ctx, cfg.OTEL)
	if err != nil {
		log.Fatal().Err(err).Msg("otel.init")
	}
	defer otel.Close()

	err = app.Run(ctx, cfg)
	if err != nil {
		log.Error().Err(err).Msg("app.Run")
	}
}
