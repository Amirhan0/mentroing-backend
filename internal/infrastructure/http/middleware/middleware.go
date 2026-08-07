package middleware

import (
	"net/http"

	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/jwt"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/metrics"
)

type Middleware struct {
	Auth    func(http.Handler) http.Handler
	Logger  func(http.Handler) http.Handler
	Metrics func(http.Handler) http.Handler
	OTel    func(http.Handler) http.Handler
}

func New(jwtManager *jwt.Manager, metricsServer *metrics.HTTPServer) *Middleware {
	return &Middleware{
		Auth:    AuthMiddleware(jwtManager),
		Logger:  LoggerMiddleware,
		Metrics: MetricsMiddleware(metricsServer),
		OTel:    OTelMiddleware,
	}
}
