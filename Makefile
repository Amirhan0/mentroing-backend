.PHONY: up down run tidy logs psql

# Поднять Postgres в фоне
up:
	docker compose up -d

# Остановить Postgres (данные сохраняются в volume)
down:
	docker compose down

# Подтянуть зависимости
tidy:
	go mod tidy

# Запустить API (Postgres должен быть поднят: make up)
run:
	go run ./cmd/api

# Логи Postgres
logs:
	docker compose logs -f postgres

# Зайти в psql внутри контейнера
psql:
	docker compose exec postgres psql -U app -d mentoring
