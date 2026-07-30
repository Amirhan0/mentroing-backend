-- =============================================
-- ЖАЛОБЫ НА ОБЪЯВЛЕНИЯ
-- =============================================
CREATE TABLE reports (
    id              BIGSERIAL PRIMARY KEY,
    reporter_id     UUID NOT NULL REFERENCES users(id),
    listing_id      UUID NOT NULL REFERENCES listings(id),
    reason          VARCHAR(50) NOT NULL,           -- spam, fraud, prohibited, wrong_category
    description     TEXT,
    status          VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending, reviewed, dismissed
    moderator_id    UUID REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at     TIMESTAMPTZ
);

-- =============================================
-- АУДИТ-ЛОГ ДЕЙСТВИЙ (для модераторов)
-- =============================================
CREATE TABLE moderation_logs (
    id              BIGSERIAL PRIMARY KEY,
    moderator_id    UUID NOT NULL REFERENCES users(id),
    listing_id      UUID REFERENCES listings(id),
    user_id         UUID REFERENCES users(id),      -- если действие над пользователем
    action          VARCHAR(50) NOT NULL,            -- approve, reject, ban_user, delete_listing
    reason          TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Индексы
CREATE INDEX idx_reports_listing ON reports(listing_id);
CREATE INDEX idx_reports_status ON reports(status);
CREATE INDEX idx_logs_moderator ON moderation_logs(moderator_id);
CREATE INDEX idx_logs_listing ON moderation_logs(listing_id);

