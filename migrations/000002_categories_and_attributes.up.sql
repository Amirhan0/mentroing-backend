-- =============================================
-- КАТЕГОРИИ (дерево через Adjacency List)
-- =============================================
CREATE TABLE categories (
    id          BIGSERIAL PRIMARY KEY,
    parent_id   BIGINT REFERENCES categories(id),
    name        VARCHAR(100) NOT NULL,
    slug        VARCHAR(100) NOT NULL UNIQUE,   -- "smartfony", "kvartiry"
    depth       INT NOT NULL DEFAULT 0,         -- 0 = корень, 1 = подкатегория
    is_leaf     BOOLEAN NOT NULL DEFAULT false, -- объявления только в листовых
    sort_order  INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Пример дерева:
-- Электроника (depth=0)
--   ├── Телефоны (depth=1, is_leaf=true)
--   ├── Ноутбуки (depth=1, is_leaf=true)
-- Транспорт (depth=0)
--   ├── Автомобили (depth=1, is_leaf=true)

-- =============================================
-- СХЕМА АТРИБУТОВ (какие поля есть у категории)
-- =============================================
CREATE TABLE category_attributes (
    id              BIGSERIAL PRIMARY KEY,
    category_id     BIGINT NOT NULL REFERENCES categories(id),
    key             VARCHAR(50) NOT NULL,          -- "brand", "ram_gb", "condition"
    name            VARCHAR(100) NOT NULL,         -- "Бренд", "Оперативная память"
    type            VARCHAR(20) NOT NULL,          -- string, number, boolean, enum, range
    is_required     BOOLEAN NOT NULL DEFAULT false,
    is_filterable   BOOLEAN NOT NULL DEFAULT false,-- показывать в фильтрах поиска?
    sort_order      INT NOT NULL DEFAULT 0,
    
    -- Для type = enum: допустимые значения
    enum_values     JSONB,                         -- ["Apple", "Samsung", "Xiaomi"]
    
    -- Для type = number: единица измерения
    unit            VARCHAR(20),                   -- "ГБ", "км", "м²"
    
    UNIQUE(category_id, key)
);

-- Индекс для быстрого получения всех атрибутов категории
CREATE INDEX idx_cat_attrs_category ON category_attributes(category_id);
