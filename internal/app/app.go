package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Amirhan0/mentoring-backend/config"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/http/middleware"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/http/router"
	httpserver "github.com/Amirhan0/mentoring-backend/internal/infrastructure/http/server"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/jwt"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/metrics"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/postgres"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/redis"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

// Dependencies holds all the external components and controllers required by the application.
type Dependencies struct {
	// Adapters
	Postgres *postgres.Pool
	Redis    *redis.Client

	// Controllers
	RouterHTTP *chi.Mux

	Metrics    *metrics.HTTPServer
	MW         *middleware.Middleware
	JWTManager *jwt.Manager
}

// Run initializes and starts the application, handling its lifecycle.
func Run(ctx context.Context, cfg config.Config) (err error) {
	var deps Dependencies

	// ---------Adapters---------
	deps.Postgres, err = postgres.New(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("pgxdriver.New: %w", err)
	}

	deps.Redis, err = redis.New(ctx, cfg.Redis)
	if err != nil {
		return fmt.Errorf("redis.New: %w", err)
	}

	// ---------Metrics, JWT, Middlewares---------
	deps.Metrics = metrics.NewHTTPServer()
	deps.JWTManager = jwt.New(cfg.JWT)
	deps.MW = middleware.New(deps.JWTManager, deps.Metrics)

	// ---------Controllers---------

	deps.RouterHTTP = router.New(deps.MW)

	// ---------Domains---------
	authDomain, err := NewAuthDomain(deps, cfg)
	if err != nil {
		return fmt.Errorf("NewAuthDomain: %w", err)
	}
    _ = authDomain // это временно

	// ---------Start http server---------
	httpserver := httpserver.New(deps.RouterHTTP, cfg.HTTP)
	log.Info().Msg("App started!")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	<-sig // wait signal

	log.Info().Msg("App got signal to stop")

	// ---------Controllers close---------
	httpserver.Close()

	// ---------Adapters close---------
	deps.Redis.Close()
	deps.Postgres.Close()

	log.Info().Msg("App stopped!")

	return nil
}
