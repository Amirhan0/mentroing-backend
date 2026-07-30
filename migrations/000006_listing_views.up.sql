-- =============================================
-- ПРОСМОТРЫ (сырые события, пишутся пачками из Redis)
-- =============================================
CREATE TABLE listing_views (
    id              BIGSERIAL PRIMARY KEY,
    listing_id      UUID NOT NULL REFERENCES listings(id),
    viewer_id       UUID REFERENCES users(id),      -- NULL для анонимов
    ip_hash         VARCHAR(64),                     -- хеш IP для уникальности
    source          VARCHAR(20),                     -- search, category, direct, share
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Партицирование по месяцам (критически важно!)
-- В продакшене эту таблицу нужно партицировать:
-- CREATE TABLE listing_views (...) PARTITION BY RANGE (created_at);
-- CREATE TABLE listing_views_2026_07 PARTITION OF listing_views
--     FOR VALUES FROM ('2026-07-01') TO ('2026-08-01');

-- Индексы
CREATE INDEX idx_views_listing ON listing_views(listing_id);
CREATE INDEX idx_views_viewer ON listing_views(viewer_id);
CREATE INDEX idx_views_source ON listing_views(source);
CREATE INDEX idx_views_date ON listing_views(created_at);
