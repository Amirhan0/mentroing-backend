package http

import (
	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/controller/http/v1"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/http/middleware"
	"github.com/go-chi/chi/v5"
)

func AuthRouter(r *chi.Mux, uc v1.UseCase, mw *middleware.Middleware) {
	authHandlers := v1.New(uc)
	
	r.Route("/api/v1/auth", func(r chi.Router) {
		// Публичные роуты
		r.Post("/login", authHandlers.Login)
		r.Post("/register", authHandlers.Register)
		r.Post("/refresh", authHandlers.Refresh)

		// Защищенные роуты (требуют JWT токен через mw.Auth)
		r.Group(func(r chi.Router) {
			r.Use(mw.Auth)
			r.Post("/logout", authHandlers.Logout)
		})
	})
}
