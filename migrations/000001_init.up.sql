-- Включение расширения для поддержки опечаток
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Тип для событий
CREATE TYPE event_type AS ENUM ('view_start', 'view_complete', 'like', 'share', 'search_query', 'click_result');

-- Тип для ролей пользователей
CREATE TYPE user_role AS ENUM ('user', 'admin', 'moderator');

-- Таблица users: Хранит данные пользователей
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    username VARCHAR(50) NOT NULL UNIQUE,
    full_name VARCHAR(100),
    role user_role NOT NULL DEFAULT 'user',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Индексы для users
CREATE UNIQUE INDEX idx_users_email ON users (email);
CREATE UNIQUE INDEX idx_users_username ON users (username);
CREATE INDEX idx_users_role ON users (role);
CREATE INDEX idx_users_created_at ON users (created_at);

-- Комментарии для users
COMMENT ON TABLE users IS 'Хранит данные пользователей';
COMMENT ON COLUMN users.id IS 'Уникальный идентификатор пользователя';
COMMENT ON COLUMN users.email IS 'Email пользователя, уникальный';
COMMENT ON COLUMN users.password_hash IS 'Хэш пароля (bcrypt)';
COMMENT ON COLUMN users.username IS 'Имя пользователя для отображения (уникальное)';
COMMENT ON COLUMN users.full_name IS 'Полное имя пользователя';
COMMENT ON COLUMN users.role IS 'Роль пользователя в системе';
COMMENT ON COLUMN users.created_at IS 'Дата создания записи';
COMMENT ON COLUMN users.updated_at IS 'Дата последнего обновления записи';

-- Таблица categories: Категории видео
CREATE TABLE categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    slug VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    parent_id INT REFERENCES categories(id) ON DELETE SET NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Таблица videos: Хранит метаданные видео
CREATE TABLE videos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL,
    description TEXT,
    video_url TEXT,
    thumbnail_url TEXT,
    duration INT NOT NULL CHECK (duration >= 0),
    uploader_id UUID REFERENCES users(id) ON DELETE SET NULL,
    category_id INT REFERENCES categories(id) ON DELETE SET NULL,
    
    -- Статистические поля
    view_count BIGINT NOT NULL DEFAULT 0,
    like_count BIGINT NOT NULL DEFAULT 0,
    dislike_count BIGINT NOT NULL DEFAULT 0,
    comment_count BIGINT NOT NULL DEFAULT 0,
    share_count BIGINT NOT NULL DEFAULT 0,
    
    -- Метрики вовлечения
    avg_watch_time DECIMAL(10,2) NOT NULL DEFAULT 0,
    click_through_rate DECIMAL(5,4) NOT NULL DEFAULT 0,
    
    -- SEO и поиск
    tags TEXT[] DEFAULT '{}',
    language VARCHAR(10) NOT NULL DEFAULT 'en',
    
    -- Поле для полнотекстового поиска
    tsvector TSVECTOR GENERATED ALWAYS AS (
        to_tsvector('russian', title || ' ' || coalesce(description, '')) ||
        to_tsvector('english', title || ' ' || coalesce(description, ''))
    ) STORED,
    
    -- Временные метки
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    published_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Индексы для categories
CREATE INDEX idx_categories_slug ON categories (slug);
CREATE INDEX idx_categories_parent_id ON categories (parent_id);

-- Индексы для videos
CREATE INDEX idx_videos_tsvector ON videos USING GIN (tsvector); -- Для полнотекстового поиска
CREATE INDEX idx_videos_title_trgm ON videos USING GIN (title gin_trgm_ops); -- Для опечаток в заголовке
CREATE INDEX idx_videos_description_trgm ON videos USING GIN (description gin_trgm_ops); -- Для опечаток в описании
CREATE INDEX idx_videos_uploader_id ON videos (uploader_id);
CREATE INDEX idx_videos_category_id ON videos (category_id);
CREATE INDEX idx_videos_view_count ON videos (view_count DESC);
CREATE INDEX idx_videos_like_count ON videos (like_count DESC);
CREATE INDEX idx_videos_comment_count ON videos (comment_count DESC);
CREATE INDEX idx_videos_published_at ON videos (published_at DESC);
CREATE INDEX idx_videos_updated_at ON videos (updated_at DESC);
CREATE INDEX idx_videos_deleted_at ON videos (deleted_at);
CREATE INDEX idx_videos_language ON videos (language);
CREATE INDEX idx_videos_tags ON videos USING GIN (tags);

-- Комментарии для categories
COMMENT ON TABLE categories IS 'Категории видео';
COMMENT ON COLUMN categories.id IS 'Уникальный идентификатор категории';
COMMENT ON COLUMN categories.name IS 'Название категории';
COMMENT ON COLUMN categories.slug IS 'URL-friendly название категории';
COMMENT ON COLUMN categories.description IS 'Описание категории';
COMMENT ON COLUMN categories.parent_id IS 'ID родительской категории для иерархии';

-- Комментарии для videos
COMMENT ON TABLE videos IS 'Хранит метаданные видео';
COMMENT ON COLUMN videos.id IS 'Уникальный идентификатор видео';
COMMENT ON COLUMN videos.title IS 'Название видео';
COMMENT ON COLUMN videos.description IS 'Описание видео';
COMMENT ON COLUMN videos.video_url IS 'URL файла видео';
COMMENT ON COLUMN videos.thumbnail_url IS 'URL миниатюры видео';
COMMENT ON COLUMN videos.duration IS 'Длительность видео в секундах';
COMMENT ON COLUMN videos.uploader_id IS 'ID пользователя, загрузившего видео';
COMMENT ON COLUMN videos.category_id IS 'ID категории видео';
COMMENT ON COLUMN videos.view_count IS 'Количество просмотров';
COMMENT ON COLUMN videos.like_count IS 'Количество лайков';
COMMENT ON COLUMN videos.dislike_count IS 'Количество дизлайков';
COMMENT ON COLUMN videos.comment_count IS 'Количество комментариев';
COMMENT ON COLUMN videos.share_count IS 'Количество репостов';
COMMENT ON COLUMN videos.avg_watch_time IS 'Среднее время просмотра в секундах';
COMMENT ON COLUMN videos.click_through_rate IS 'CTR в процентах';
COMMENT ON COLUMN videos.tags IS 'Массив тегов для видео';
COMMENT ON COLUMN videos.language IS 'Язык контента (ru, en, etc.)';
COMMENT ON COLUMN videos.tsvector IS 'Генерируемый вектор для полнотекстового поиска (RU/EN)';
COMMENT ON COLUMN videos.created_at IS 'Дата создания записи';
COMMENT ON COLUMN videos.updated_at IS 'Дата последнего обновления';
COMMENT ON COLUMN videos.published_at IS 'Дата публикации видео';
COMMENT ON COLUMN videos.deleted_at IS 'Дата мягкого удаления';

-- Таблица events: Хранит события взаимодействия
CREATE TABLE events (
    event_id UUID PRIMARY KEY,
    ts TIMESTAMP WITH TIME ZONE NOT NULL,
    type event_type NOT NULL,
    session_id UUID NOT NULL,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    video_id UUID REFERENCES videos(id) ON DELETE SET NULL,
    query TEXT,
    dwell_ms INT CHECK (dwell_ms >= 0),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Индексы для events
CREATE INDEX idx_events_ts ON events (ts); -- Для аналитики по времени
CREATE INDEX idx_events_type ON events (type); -- Для фильтрации по типу
CREATE INDEX idx_events_user_id ON events (user_id); -- Для рекомендаций
CREATE INDEX idx_events_video_id ON events (video_id); -- Для аналитики по видео

-- Комментарии для events
COMMENT ON TABLE events IS 'Хранит события взаимодействия';
COMMENT ON COLUMN events.event_id IS 'Уникальный идентификатор события (идемпотентность)';
COMMENT ON COLUMN events.ts IS 'Время события';
COMMENT ON COLUMN events.type IS 'Тип события (enum)';
COMMENT ON COLUMN events.session_id IS 'Идентификатор сессии';
COMMENT ON COLUMN events.user_id IS 'ID пользователя (опционально)';
COMMENT ON COLUMN events.video_id IS 'ID видео (опционально)';
COMMENT ON COLUMN events.query IS 'Поисковый запрос (для search_query)';
COMMENT ON COLUMN events.dwell_ms IS 'Время взаимодействия (для click_result)';
COMMENT ON COLUMN events.created_at IS 'Дата создания записи';

-- Таблица user_video_interactions: Агрегированные взаимодействия для рекомендаций (опционально)
CREATE TABLE user_video_interactions (
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    video_id UUID REFERENCES videos(id) ON DELETE CASCADE,
    view_count INT NOT NULL DEFAULT 0 CHECK (view_count >= 0),
    like_count INT NOT NULL DEFAULT 0 CHECK (like_count >= 0),
    last_interaction TIMESTAMP WITH TIME ZONE,
    PRIMARY KEY (user_id, video_id)
);

-- Индексы для user_video_interactions
CREATE INDEX idx_user_video_interactions_user_id ON user_video_interactions (user_id);

-- Комментарии для user_video_interactions
COMMENT ON TABLE user_video_interactions IS 'Агрегированные взаимодействия пользователя с видео для рекомендаций';
COMMENT ON COLUMN user_video_interactions.user_id IS 'ID пользователя';
COMMENT ON COLUMN user_video_interactions.video_id IS 'ID видео';
COMMENT ON COLUMN user_video_interactions.view_count IS 'Количество просмотров';
COMMENT ON COLUMN user_video_interactions.like_count IS 'Количество лайков';
COMMENT ON COLUMN user_video_interactions.last_interaction IS 'Дата последнего взаимодействия';
