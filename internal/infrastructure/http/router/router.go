package router

import (
	"net/http"

	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/http/middleware"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

func New(mw *middleware.Middleware) *chi.Mux {
	r := chi.NewRouter()

	// 1. Глобальные базовые middleware (для ВСЕХ запросов)
	r.Use(chiMiddleware.Recoverer)
	r.Use(mw.Logger)
	r.Use(mw.Metrics)
	r.Use(mw.OTel)

	// Liveness & Readiness пробы Kubernetes
	r.Get("/live", probe)
	r.Get("/ready", probe)

	return r
}

func probe(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
