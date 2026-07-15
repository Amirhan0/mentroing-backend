package user

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Register собирает фичу и вешает её маршруты на общий mux.
// Всё, что нужно фиче извне — это пул к БД. Точка входа (main.go)
// не знает про repository/service, только вызывает Register.
func Register(mux *http.ServeMux, db *pgxpool.Pool) {
	repo := NewRepository(db)
	svc := NewService(repo)
	h := NewHandler(svc)

	mux.HandleFunc("POST /users", h.Create)
	mux.HandleFunc("GET /users", h.List)
	mux.HandleFunc("GET /users/{id}", h.Get)
}
