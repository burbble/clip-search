package video

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	dto "github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	domainErrors "github.com/burbble/clip-search/internal/domain/errors"
	"github.com/burbble/clip-search/pkg/postgres"
)

type postgresRepository struct {
	pg *postgres.Postgres
}

func NewPostgresRepository(pg *postgres.Postgres) Repository {
	return &postgresRepository{
		pg: pg,
	}
}

func (r *postgresRepository) Create(ctx context.Context, video *entity.Video) error {
	query := r.pg.Builder.Insert("videos").
		Columns(
			"id", "title", "description", "video_url", "thumbnail_url",
			"duration", "uploader_id", "category_id", "view_count",
			"like_count", "dislike_count", "comment_count", "share_count",
			"avg_watch_time", "click_through_rate", "tags", "language",
			"created_at", "updated_at", "published_at",
		).
		Values(
			video.ID, video.Title, video.Description, video.VideoURL, video.ThumbnailURL,
			video.Duration, video.UploaderID, video.CategoryID, video.ViewCount,
			video.LikeCount, video.DislikeCount, video.CommentCount, video.ShareCount,
			video.AvgWatchTime, video.ClickThroughRate, video.Tags, video.Language,
			video.CreatedAt, video.UpdatedAt, video.PublishedAt,
		)

	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = r.pg.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("failed to create video: %w", err)
	}

	return nil
}

func (r *postgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Video, error) {
	query := r.pg.Builder.Select(
		"id", "title", "description", "video_url", "thumbnail_url",
		"duration", "uploader_id", "category_id", "view_count",
		"like_count", "dislike_count", "comment_count", "share_count",
		"avg_watch_time", "click_through_rate", "tags", "language",
		"created_at", "updated_at", "published_at", "deleted_at",
	).
		From("videos").
		Where(squirrel.Eq{"id": id}).
		Where(squirrel.Eq{"deleted_at": nil})

	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	row := r.pg.Pool.QueryRow(ctx, sql, args...)

	video := &entity.Video{}
	err = row.Scan(
		&video.ID, &video.Title, &video.Description, &video.VideoURL, &video.ThumbnailURL,
		&video.Duration, &video.UploaderID, &video.CategoryID, &video.ViewCount,
		&video.LikeCount, &video.DislikeCount, &video.CommentCount, &video.ShareCount,
		&video.AvgWatchTime, &video.ClickThroughRate, &video.Tags, &video.Language,
		&video.CreatedAt, &video.UpdatedAt, &video.PublishedAt, &video.DeletedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domainErrors.NewNotFoundError("video", id.String())
		}
		return nil, fmt.Errorf("failed to get video: %w", err)
	}

	return video, nil
}

func (r *postgresRepository) GetPopular(ctx context.Context, limit, offset int, days int) ([]*entity.Video, int64, error) {
	baseQuery := r.pg.Builder.Select(
		"id", "title", "description", "video_url", "thumbnail_url",
		"duration", "uploader_id", "category_id", "view_count",
		"like_count", "dislike_count", "comment_count", "share_count",
		"avg_watch_time", "click_through_rate", "tags", "language",
		"created_at", "updated_at", "published_at", "deleted_at",
		"COUNT(*) OVER() AS total_count",
	).
		From("videos").
		Where(squirrel.Eq{"deleted_at": nil}).
		Where(squirrel.GtOrEq{"published_at": time.Now().AddDate(0, 0, -days)}).
		OrderBy("view_count DESC", "like_count DESC", "created_at DESC")

	paginatedQuery := baseQuery.Limit(uint64(limit)).Offset(uint64(offset))

	sql, args, err := paginatedQuery.ToSql()
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pg.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get popular videos: %w", err)
	}
	defer rows.Close()

	var videos []*entity.Video
	var totalCount int64
	for rows.Next() {
		video := &entity.Video{}
		err := rows.Scan(
			&video.ID, &video.Title, &video.Description, &video.VideoURL, &video.ThumbnailURL,
			&video.Duration, &video.UploaderID, &video.CategoryID, &video.ViewCount,
			&video.LikeCount, &video.DislikeCount, &video.CommentCount, &video.ShareCount,
			&video.AvgWatchTime, &video.ClickThroughRate, &video.Tags, &video.Language,
			&video.CreatedAt, &video.UpdatedAt, &video.PublishedAt, &video.DeletedAt,
			&totalCount,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan video: %w", err)
		}
		videos = append(videos, video)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating videos: %w", err)
	}

	return videos, totalCount, nil
}

func (r *postgresRepository) GetMostCommented(ctx context.Context, limit, offset int, days int) ([]*entity.Video, int64, error) {
	baseQuery := r.pg.Builder.Select(
		"id", "title", "description", "video_url", "thumbnail_url",
		"duration", "uploader_id", "category_id", "view_count",
		"like_count", "dislike_count", "comment_count", "share_count",
		"avg_watch_time", "click_through_rate", "tags", "language",
		"created_at", "updated_at", "published_at", "deleted_at",
		"COUNT(*) OVER() AS total_count",
	).
		From("videos").
		Where(squirrel.Eq{"deleted_at": nil}).
		Where(squirrel.GtOrEq{"published_at": time.Now().AddDate(0, 0, -days)}).
		OrderBy("comment_count DESC", "view_count DESC", "created_at DESC")

	paginatedQuery := baseQuery.Limit(uint64(limit)).Offset(uint64(offset))

	sql, args, err := paginatedQuery.ToSql()
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pg.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get commented videos: %w", err)
	}
	defer rows.Close()

	var videos []*entity.Video
	var totalCount int64
	for rows.Next() {
		video := &entity.Video{}
		err := rows.Scan(
			&video.ID, &video.Title, &video.Description, &video.VideoURL, &video.ThumbnailURL,
			&video.Duration, &video.UploaderID, &video.CategoryID, &video.ViewCount,
			&video.LikeCount, &video.DislikeCount, &video.CommentCount, &video.ShareCount,
			&video.AvgWatchTime, &video.ClickThroughRate, &video.Tags, &video.Language,
			&video.CreatedAt, &video.UpdatedAt, &video.PublishedAt, &video.DeletedAt,
			&totalCount,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan video: %w", err)
		}
		videos = append(videos, video)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating videos: %w", err)
	}

	return videos, totalCount, nil
}

func (r *postgresRepository) GetRandom(ctx context.Context, limit int) ([]*entity.Video, int64, error) {

	return r.GetPopular(ctx, limit, 0, 30)
}

func (r *postgresRepository) Search(ctx context.Context, query string, limit, offset int) ([]*entity.Video, int64, error) {
	if query == "" {
		return []*entity.Video{}, 0, nil
	}

	searchQuery := strings.TrimSpace(query)

	baseQuery := `
		SELECT DISTINCT 
			id, title, description, video_url, thumbnail_url,
			duration, uploader_id, category_id, view_count,
			like_count, dislike_count, comment_count, share_count,
			avg_watch_time, click_through_rate, tags, language,
			created_at, updated_at, published_at, deleted_at,
			-- Calculate relevance score
			GREATEST(
				-- Full-text search relevance
				ts_rank(to_tsvector('russian', COALESCE(title, '')), plainto_tsquery('russian', $1)) * 2.0,
				ts_rank(to_tsvector('english', COALESCE(title, '')), plainto_tsquery('english', $1)) * 2.0,
				ts_rank(to_tsvector('russian', COALESCE(description, '')), plainto_tsquery('russian', $1)) * 1.0,
				ts_rank(to_tsvector('english', COALESCE(description, '')), plainto_tsquery('english', $1)) * 1.0,
				-- Similarity search for typo tolerance (higher weight for titles)
				similarity(title, $1) * 1.5,
				similarity(description, $1) * 0.8,
				-- Word similarity for partial matches
				word_similarity($1, title) * 1.2,
				word_similarity($1, description) * 0.6
			) as relevance_score
		FROM videos 
		WHERE deleted_at IS NULL 
		AND (
			-- Full-text search in Russian
			(to_tsvector('russian', COALESCE(title, '')) @@ plainto_tsquery('russian', $1)) OR
			(to_tsvector('russian', COALESCE(description, '')) @@ plainto_tsquery('russian', $1)) OR
			-- Full-text search in English  
			(to_tsvector('english', COALESCE(title, '')) @@ plainto_tsquery('english', $1)) OR
			(to_tsvector('english', COALESCE(description, '')) @@ plainto_tsquery('english', $1)) OR
			-- Similarity search for typo tolerance (lowered thresholds)
			(similarity(title, $1) > 0.15) OR
			(similarity(description, $1) > 0.1) OR
			-- Word similarity for partial word matches
			(word_similarity($1, title) > 0.2) OR
			(word_similarity($1, description) > 0.15) OR
			-- Tags search
			($1 = ANY(tags)) OR
			-- Case-insensitive LIKE search as fallback
			(LOWER(title) LIKE LOWER('%' || $1 || '%')) OR
			(LOWER(description) LIKE LOWER('%' || $1 || '%'))
		)
		ORDER BY relevance_score DESC, view_count DESC, created_at DESC
		LIMIT $2 OFFSET $3`

	countQuery := `
		SELECT COUNT(DISTINCT id)
		FROM videos 
		WHERE deleted_at IS NULL 
		AND (
			(to_tsvector('russian', COALESCE(title, '')) @@ plainto_tsquery('russian', $1)) OR
			(to_tsvector('russian', COALESCE(description, '')) @@ plainto_tsquery('russian', $1)) OR
			(to_tsvector('english', COALESCE(title, '')) @@ plainto_tsquery('english', $1)) OR
			(to_tsvector('english', COALESCE(description, '')) @@ plainto_tsquery('english', $1)) OR
			(similarity(title, $1) > 0.15) OR
			(similarity(description, $1) > 0.1) OR
			(word_similarity($1, title) > 0.2) OR
			(word_similarity($1, description) > 0.15) OR
			($1 = ANY(tags)) OR
			(LOWER(title) LIKE LOWER('%' || $1 || '%')) OR
			(LOWER(description) LIKE LOWER('%' || $1 || '%'))
		)`

	var total int64
	err := r.pg.Pool.QueryRow(ctx, countQuery, searchQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count search results: %w", err)
	}

	rows, err := r.pg.Pool.Query(ctx, baseQuery, searchQuery, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to execute search query: %w", err)
	}
	defer rows.Close()

	var videos []*entity.Video
	for rows.Next() {
		video := &entity.Video{}
		var relevanceScore float64

		err := rows.Scan(
			&video.ID,
			&video.Title,
			&video.Description,
			&video.VideoURL,
			&video.ThumbnailURL,
			&video.Duration,
			&video.UploaderID,
			&video.CategoryID,
			&video.ViewCount,
			&video.LikeCount,
			&video.DislikeCount,
			&video.CommentCount,
			&video.ShareCount,
			&video.AvgWatchTime,
			&video.ClickThroughRate,
			&video.Tags,
			&video.Language,
			&video.CreatedAt,
			&video.UpdatedAt,
			&video.PublishedAt,
			&video.DeletedAt,
			&relevanceScore,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan video row: %w", err)
		}

		videos = append(videos, video)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating over search results: %w", err)
	}

	return videos, total, nil
}

func (r *postgresRepository) GetColdStartRecommendations(ctx context.Context, limit int) ([]*entity.Video, error) {

	videos, _, err := r.GetPopular(ctx, limit, 0, 7)
	return videos, err
}

func (r *postgresRepository) Update(ctx context.Context, video *entity.Video) error {

	return fmt.Errorf("update not implemented yet")
}

func (r *postgresRepository) UpdateStatistics(ctx context.Context, videoID uuid.UUID, stats dto.VideoAnalyticsStats) error {

	return fmt.Errorf("update statistics not implemented yet")
}

func (r *postgresRepository) Delete(ctx context.Context, videoID uuid.UUID) error {

	return fmt.Errorf("delete not implemented yet")
}

func (r *postgresRepository) List(ctx context.Context, limit, offset int) ([]*entity.Video, error) {

	return nil, fmt.Errorf("list not implemented yet")
}

func (r *postgresRepository) Count(ctx context.Context) (int64, error) {
	query := "SELECT COUNT(*) FROM videos WHERE deleted_at IS NULL"
	var count int64
	err := r.pg.Pool.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count videos: %w", err)
	}
	return count, nil
}

func (r *postgresRepository) GetByUploader(ctx context.Context, uploaderID uuid.UUID, limit, offset int) ([]*entity.Video, error) {

	return nil, fmt.Errorf("get by uploader not implemented yet")
}

func (r *postgresRepository) GetByCategory(ctx context.Context, categoryID int, limit, offset int) ([]*entity.Video, error) {

	return nil, fmt.Errorf("get by category not implemented yet")
}
