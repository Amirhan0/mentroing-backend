-- 1. Включить расширение PostGIS (для геолокации)
CREATE EXTENSION IF NOT EXISTS postgis;

-- 2. Настройки для полнотекстового поиска (русский язык)
-- Убедиться, что словарь russian установлен:
-- \dF russian  (в psql)

-- 3. Настройки производительности (postgresql.conf для dev):
-- shared_buffers = 256MB
-- effective_cache_size = 1GB
-- work_mem = 16MB
-- maintenance_work_mem = 128MB

-- =============================================
-- ПОЛЬЗОВАТЕЛИ
-- =============================================
CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    phone         VARCHAR(20) UNIQUE,          -- основной способ входа
    email         VARCHAR(255) UNIQUE,
    password_hash VARCHAR(255) NOT NULL,       -- bcrypt / argon2
    name          VARCHAR(100) NOT NULL,
    avatar_url    TEXT,
    role          VARCHAR(20) NOT NULL DEFAULT 'user',  -- user, moderator, admin
    is_verified   BOOLEAN NOT NULL DEFAULT false,       -- подтвердил телефон/email
    status        VARCHAR(20) NOT NULL DEFAULT 'active',-- active, banned, deleted
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at    TIMESTAMPTZ
);

-- Сессии / Refresh-токены (хранятся в БД для возможности отзыва)
CREATE TABLE refresh_tokens (
    id          BIGSERIAL PRIMARY KEY,
    user_id     UUID NOT NULL REFERENCES users(id),
    token_hash  VARCHAR(255) NOT NULL UNIQUE,  -- хеш, не сам токен!
    expires_at  TIMESTAMPTZ NOT NULL,
    revoked     BOOLEAN NOT NULL DEFAULT false,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Коды подтверждения (SMS/Email)
CREATE TABLE verification_codes (
    id          BIGSERIAL PRIMARY KEY,
    user_id     UUID NOT NULL REFERENCES users(id),
    code        VARCHAR(6) NOT NULL,
    type        VARCHAR(20) NOT NULL,           -- sms, email, password_reset
    expires_at  TIMESTAMPTZ NOT NULL,
    used        BOOLEAN NOT NULL DEFAULT false,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Индексы
CREATE INDEX idx_users_phone ON users(phone) WHERE deleted_at IS NULL;
CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_hash ON refresh_tokens(token_hash);
