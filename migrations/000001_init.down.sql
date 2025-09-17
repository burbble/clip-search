-- Drop indexes first (будут удалены автоматически с таблицами, но явно указываем)
DROP INDEX IF EXISTS idx_videos_description_trgm;

-- Drop tables in reverse order due to foreign key constraints
DROP TABLE IF EXISTS user_video_interactions;
DROP TABLE IF EXISTS events;
DROP TABLE IF EXISTS videos;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS users;

-- Drop custom types
DROP TYPE IF EXISTS event_type;
DROP TYPE IF EXISTS user_role;
