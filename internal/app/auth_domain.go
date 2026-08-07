package app

import (
	"fmt"

	"github.com/Amirhan0/mentoring-backend/config"
	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/adapter/postgres"
	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/adapter/redis"
	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/controller/http"
	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/usecase"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/jwt"
)

type AuthDomain struct {
	postgres *postgres.Postgres
	redis    *redis.Redis
	tokens   *jwt.Manager
}

func NewAuthDomain(deps Dependencies, cfg config.Config) (*AuthDomain, error) {
	if deps.Postgres == nil {
		return &AuthDomain{}, fmt.Errorf("postgres not init")
	}

	var domain AuthDomain
	domain.postgres = postgres.New(deps.Postgres)
	domain.tokens = deps.JWTManager

	authUseCase := usecase.New(
		domain.postgres,
		domain.redis,
		domain.tokens,
	)

	http.AuthRouter(deps.RouterHTTP, authUseCase, deps.MW)
	return &domain, nil
}
