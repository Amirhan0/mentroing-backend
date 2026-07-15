// cmd/api — точка входа приложения. Здесь мы «собираем» все части вместе:
// читаем конфиг, подключаемся к БД, накатываем миграции, регистрируем фичи
// и запускаем HTTP-сервер с корректным завершением (graceful shutdown).
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"mentoring-backend/internal/config"
	"mentoring-backend/internal/database"
	"mentoring-backend/internal/feature/user"
)

func main() {
	// .env не обязателен (в проде переменные приходят из окружения),
	// поэтому ошибку просто игнорируем.
	_ = godotenv.Load()

	cfg := config.Load()

	ctx := context.Background()

	// 1. Подключение к Postgres.
	pool, err := database.New(ctx, cfg.DB.DSN())
	if err != nil {
		log.Fatalf("база: %v", err)
	}
	defer pool.Close()

	// 2. Миграции — при каждом старте, применяются только новые.
	if err := database.Migrate(ctx, pool); err != nil {
		log.Fatalf("миграции: %v", err)
	}

	// 3. Роутер и регистрация фич. Новую фичу добавляешь одной строкой ниже.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	user.Register(mux, pool)
	// order.Register(mux, pool)
	// payment.Register(mux, pool)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// 4. Запуск сервера в отдельной горутине.
	go func() {
		log.Printf("сервер слушает %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("сервер: %v", err)
		}
	}()

	// 5. Ждём сигнал остановки (Ctrl+C) и корректно гасим сервер.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("останавливаюсь...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
