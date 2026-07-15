# mentoring-backend

Демо-бэкенд на Go с **feature-first** архитектурой и PostgreSQL.
Цель — показать, как организовать проект так, чтобы каждая фича жила в своей папке.

## Идея feature-first

Код группируется **по фичам**, а не по слоям. Чтобы понять или изменить
«пользователей» — открываешь один пакет `internal/feature/user`, где рядом лежат
модель, репозиторий (SQL), сервис (логика) и хендлер (HTTP).

```
cmd/api/main.go              # сборка приложения: конфиг → БД → миграции → фичи → сервер
internal/
  config/                    # настройки из переменных окружения
  database/                  # подключение к Postgres + раннер миграций
    migrations/*.sql         # SQL-миграции (вшиты в бинарник через //go:embed)
  feature/
    user/                    # ← ФИЧА целиком в одной папке
      model.go               #   доменная модель
      repository.go          #   работа с БД (только здесь есть SQL)
      service.go             #   бизнес-логика и валидация
      handler.go             #   HTTP: парсинг запроса → сервис → ответ
      routes.go              #   регистрация маршрутов фичи
```

Поток данных внутри фичи:
`HTTP (handler) → Service (логика) → Repository (SQL) → Postgres`

## Запуск

Нужны установленные **Go 1.23+** и **Docker**.

```bash
cp .env.example .env      # настройки (значения совпадают с docker-compose)
make up                   # поднять Postgres в Docker
make tidy                 # скачать зависимости
make run                  # запустить API на :8080
```

При старте приложение само накатывает миграции (создаёт таблицы).

## Проверка (curl)

```bash
# health-check
curl localhost:8080/health

# создать пользователя
curl -X POST localhost:8080/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Аня","email":"anya@example.com"}'

# список
curl localhost:8080/users

# получить по id
curl localhost:8080/users/1
```

## Как добавить новую фичу

1. Создай папку `internal/feature/<name>` по образцу `user`.
2. Добавь миграцию `internal/database/migrations/00X_<name>.sql`.
3. В `cmd/api/main.go` добавь одну строку: `<name>.Register(mux, pool)`.

Всё — фича изолирована и не размазана по проекту.
