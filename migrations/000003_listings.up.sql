-- =============================================
-- ОБЪЯВЛЕНИЯ
-- =============================================
CREATE TABLE listings (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    seller_id       UUID NOT NULL REFERENCES users(id),
    category_id     BIGINT NOT NULL REFERENCES categories(id),
    
    -- Основная информация
    title           VARCHAR(200) NOT NULL,
    description     TEXT NOT NULL,
    price           BIGINT NOT NULL,              -- цена в копейках/центах! (избегаем float)
    currency        VARCHAR(3) NOT NULL DEFAULT 'RUB',
    is_negotiable   BOOLEAN NOT NULL DEFAULT false, -- "Торг уместен"
    
    -- Геолокация
    city            VARCHAR(100),
    address         VARCHAR(500),
    coordinates     GEOGRAPHY(POINT, 4326),       -- PostGIS: (lon, lat)
    
    -- Динамические атрибуты (значения)
    attributes      JSONB NOT NULL DEFAULT '{}',
    -- Пример: {"brand": "Apple", "ram_gb": 8, "condition": "good", "storage_gb": 256}
    
    -- Статусы: draft, moderation, active, sold, archived, rejected
    status          VARCHAR(20) NOT NULL DEFAULT 'draft',
    
    -- Счётчики (денормализация для производительности)
    views_count     INT NOT NULL DEFAULT 0,
    favorites_count INT NOT NULL DEFAULT 0,
    
    -- Метаданные модерации
    moderation_note TEXT,
    published_at    TIMESTAMPTZ,                  -- когда стало active
    expires_at      TIMESTAMPTZ,                  -- авто-архивация через 30 дней
    
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at      TIMESTAMPTZ
);

-- =============================================
-- МЕДИА (фото/видео)
-- =============================================
CREATE TABLE listing_images (
    id              BIGSERIAL PRIMARY KEY,
    listing_id      UUID NOT NULL REFERENCES listings(id) ON DELETE CASCADE,
    url             TEXT NOT NULL,                 -- полный URL в S3
    thumbnail_url   TEXT,                          -- URL миниатюры (200x200)
    sort_order      INT NOT NULL DEFAULT 0,        -- порядок на карусели
    is_main         BOOLEAN NOT NULL DEFAULT false,-- главное фото
    file_size       INT,                           -- байты
    width           INT,
    height          INT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- =============================================
-- ИЗБРАННОЕ
-- =============================================
CREATE TABLE favorites (
    user_id     UUID NOT NULL REFERENCES users(id),
    listing_id  UUID NOT NULL REFERENCES listings(id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, listing_id)
);

-- Поиск активных объявлений продавца
CREATE INDEX idx_listings_seller ON listings(seller_id, status)
    WHERE deleted_at IS NULL;

-- Поиск по категории
CREATE INDEX idx_listings_category ON listings(category_id, status, published_at DESC)
    WHERE deleted_at IS NULL;

-- GIN-индекс для полнотекстового поиска по заголовку и описанию
CREATE INDEX idx_listings_search ON listings
    USING GIN (to_tsvector('russian', title || ' ' || description))
    WHERE status = 'active' AND deleted_at IS NULL;

-- GIN-индекс для фильтрации по JSONB-атрибутам
CREATE INDEX idx_listings_attributes ON listings USING GIN (attributes)
    WHERE status = 'active' AND deleted_at IS NULL;

-- PostGIS: поиск "рядом со мной"
CREATE INDEX idx_listings_geo ON listings USING GIST (coordinates)
    WHERE coordinates IS NOT NULL AND status = 'active';

-- Избранное пользователя
CREATE INDEX idx_favorites_user ON favorites(user_id, created_at DESC);
