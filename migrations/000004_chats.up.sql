-- =============================================
-- ЧАТЫ (один чат = два пользователя + одно объявление)
-- =============================================
CREATE TABLE chats (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id      UUID NOT NULL REFERENCES listings(id),
    buyer_id        UUID NOT NULL REFERENCES users(id),
    seller_id       UUID NOT NULL REFERENCES users(id),
    
    last_message_at TIMESTAMPTZ,
    last_message_preview TEXT,                     -- денормализация для списка чатов
    
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    
    -- Уникальность: один чат между buyer и seller по конкретному объявлению
    UNIQUE(listing_id, buyer_id, seller_id)
);

-- =============================================
-- СООБЩЕНИЯ
-- =============================================
CREATE TABLE messages (
    id              BIGSERIAL PRIMARY KEY,          -- BIGSERIAL для быстрой пагинации по курсору
    chat_id         UUID NOT NULL REFERENCES chats(id),
    sender_id       UUID NOT NULL REFERENCES users(id),
    content         TEXT NOT NULL,
    type            VARCHAR(20) NOT NULL DEFAULT 'text', -- text, image, system
    
    -- Статусы прочтения
    is_read         BOOLEAN NOT NULL DEFAULT false,
    read_at         TIMESTAMPTZ,
    
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- =============================================
-- СТАТУС ПРОЧТЕНИЯ ЧАТА (для "непрочитано: 3")
-- =============================================
CREATE TABLE chat_read_status (
    chat_id         UUID NOT NULL REFERENCES chats(id),
    user_id         UUID NOT NULL REFERENCES users(id),
    last_read_msg   BIGINT NOT NULL DEFAULT 0,     -- ID последнего прочитанного сообщения
    unread_count    INT NOT NULL DEFAULT 0,
    PRIMARY KEY (chat_id, user_id)
);

-- Индексы для чата
CREATE INDEX idx_chats_buyer ON chats(buyer_id, last_message_at DESC);
CREATE INDEX idx_chats_seller ON chats(seller_id, last_message_at DESC);
CREATE INDEX idx_messages_chat ON messages(chat_id, created_at);
