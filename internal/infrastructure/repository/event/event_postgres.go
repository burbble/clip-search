package event

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/burbble/clip-search/internal/domain/entity"
	domainErrors "github.com/burbble/clip-search/internal/domain/errors"
	"github.com/burbble/clip-search/pkg/postgres"

	dto "github.com/burbble/clip-search/internal/domain/dto"
)

type postgresRepository struct {
	pg *postgres.Postgres
}

func NewPostgresRepository(pg *postgres.Postgres) Repository {
	return &postgresRepository{
		pg: pg,
	}
}

func (r *postgresRepository) Create(ctx context.Context, event *entity.Event) error {
	query := r.pg.Builder.Insert("events").
		Columns(
			"event_id", "type", "user_id", "session_id", "video_id",
			"query", "dwell_ms", "created_at", "ts",
		).
		Values(
			event.EventID, event.Type, event.UserID, event.SessionID,
			event.VideoID, event.Query, event.DwellTime, event.CreatedAt, event.TS,
		).
		Suffix("ON CONFLICT (event_id) DO NOTHING")

	sql, args, err := query.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	_, err = r.pg.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}

	return nil
}

func (r *postgresRepository) CreateBatch(ctx context.Context, events []*entity.Event) (createdCount int, skippedCount int, err error) {
	if len(events) == 0 {
		return 0, 0, nil
	}

	tx, err := r.pg.Pool.Begin(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	query := r.pg.Builder.Insert("events").
		Columns(
			"event_id", "type", "user_id", "session_id", "video_id",
			"query", "dwell_ms", "created_at", "ts",
		).
		Suffix("ON CONFLICT (event_id) DO NOTHING RETURNING event_id")

	for _, event := range events {
		query = query.Values(
			event.EventID, event.Type, event.UserID, event.SessionID,
			event.VideoID, event.Query, event.DwellTime, event.CreatedAt, event.TS,
		)
	}

	sql, args, err := query.ToSql()
	if err != nil {
		return 0, 0, fmt.Errorf("failed to build batch query: %w", err)
	}

	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to execute batch: %w", err)
	}
	defer rows.Close()

	createdCount = 0
	for rows.Next() {
		var eventID uuid.UUID
		if err := rows.Scan(&eventID); err != nil {
			return 0, 0, fmt.Errorf("failed to scan event_id from batch insert: %w", err)
		}
		createdCount++
	}

	skippedCount = len(events) - createdCount

	err = tx.Commit(ctx)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return createdCount, skippedCount, nil
}

func (r *postgresRepository) GetByEventID(ctx context.Context, eventID uuid.UUID) (*entity.Event, error) {
	query := `
		SELECT event_id, type, user_id, session_id, video_id, query, dwell_ms, created_at, ts
		FROM events 
		WHERE event_id = $1`

	row := r.pg.Pool.QueryRow(ctx, query, eventID)

	event := &entity.Event{}
	err := row.Scan(
		&event.EventID, &event.Type, &event.UserID, &event.SessionID,
		&event.VideoID, &event.Query, &event.DwellTime, &event.CreatedAt, &event.TS,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domainErrors.NewNotFoundError("event", eventID.String())
		}
		return nil, fmt.Errorf("failed to get event by event_id: %w", err)
	}

	return event, nil
}

func (r *postgresRepository) Exists(ctx context.Context, eventID uuid.UUID) (bool, error) {
	query := "SELECT 1 FROM events WHERE event_id = $1 LIMIT 1"

	var exists int
	err := r.pg.Pool.QueryRow(ctx, query, eventID).Scan(&exists)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, fmt.Errorf("failed to check event existence: %w", err)
	}

	return true, nil
}

func (r *postgresRepository) GetUserHistory(ctx context.Context, userID uuid.UUID, days int, limit int) ([]*entity.Event, error) {
	query := `
		SELECT event_id, type, user_id, session_id, video_id, query, dwell_ms, created_at, ts
		FROM events 
		WHERE user_id = $1 AND created_at >= $2
		ORDER BY created_at DESC
		LIMIT $3`

	since := time.Now().AddDate(0, 0, -days)
	rows, err := r.pg.Pool.Query(ctx, query, userID, since, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get user history: %w", err)
	}
	defer rows.Close()

	var events []*entity.Event
	for rows.Next() {
		event := &entity.Event{}
		err := rows.Scan(
			&event.EventID, &event.Type, &event.UserID, &event.SessionID,
			&event.VideoID, &event.Query, &event.DwellTime, &event.CreatedAt, &event.TS,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, event)
	}

	return events, nil
}

func (r *postgresRepository) GetSessionActivity(ctx context.Context, sessionID uuid.UUID) ([]*entity.Event, error) {
	query := `
		SELECT event_id, type, user_id, session_id, video_id, query, dwell_ms, created_at, ts
		FROM events 
		WHERE session_id = $1
		ORDER BY created_at DESC
		LIMIT 100`

	rows, err := r.pg.Pool.Query(ctx, query, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get session activity: %w", err)
	}
	defer rows.Close()

	var events []*entity.Event
	for rows.Next() {
		event := &entity.Event{}
		err := rows.Scan(
			&event.EventID, &event.Type, &event.UserID, &event.SessionID,
			&event.VideoID, &event.Query, &event.DwellTime, &event.CreatedAt, &event.TS,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, event)
	}

	return events, nil
}

func (r *postgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Event, error) {
	return nil, fmt.Errorf("GetByID not implemented yet")
}

func (r *postgresRepository) GetVideoEvents(ctx context.Context, videoID uuid.UUID, limit, offset int) ([]*entity.Event, error) {
	return nil, fmt.Errorf("GetVideoEvents not implemented yet")
}

func (r *postgresRepository) GetSearchQueries(ctx context.Context, from, to time.Time, limit, offset int) ([]*entity.Event, error) {
	return nil, fmt.Errorf("GetSearchQueries not implemented yet")
}

func (r *postgresRepository) GetVideoStats(ctx context.Context, videoID uuid.UUID, from, to time.Time) (*dto.VideoAnalyticsStats, error) {
	query := `
		SELECT 
			COUNT(CASE WHEN type = 'view_start' THEN 1 END) AS view_count,
			COUNT(CASE WHEN type = 'view_complete' THEN 1 END) AS complete_view_count,
			COUNT(CASE WHEN type = 'like' THEN 1 END) AS like_count,
			COUNT(CASE WHEN type = 'dislike' THEN 1 END) AS dislike_count,
			COUNT(CASE WHEN type = 'share' THEN 1 END) AS share_count,
			COALESCE(AVG(CASE WHEN type = 'view_complete' THEN dwell_ms END), 0) AS avg_watch_time_ms,
			COALESCE(SUM(CASE WHEN type = 'view_complete' THEN dwell_ms END), 0) AS total_watch_time_ms,
			COUNT(DISTINCT user_id) FILTER (WHERE user_id IS NOT NULL AND type = 'view_start') AS unique_viewers
		FROM events
		WHERE video_id = $1 AND created_at BETWEEN $2 AND $3`

	stats := &dto.VideoAnalyticsStats{VideoID: videoID}
	err := r.pg.Pool.QueryRow(ctx, query, videoID, from, to).Scan(
		&stats.ViewCount,
		&stats.CompleteViewCount,
		&stats.LikeCount,
		&stats.DislikeCount,
		&stats.ShareCount,
		&stats.AvgWatchTimeMs,
		&stats.TotalWatchTimeMs,
		&stats.UniqueViewers,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get video stats: %w", err)
	}

	stats.ClickThroughRate = 0.0

	return stats, nil
}

func (r *postgresRepository) GetOverallStats(ctx context.Context, from, to time.Time) (*dto.OverallAnalyticsStats, error) {
	query := `
		SELECT 
			COUNT(CASE WHEN type = 'view_start' THEN 1 END) AS total_views,
			COUNT(DISTINCT user_id) FILTER (WHERE user_id IS NOT NULL) AS total_users,
			COUNT(DISTINCT video_id) FILTER (WHERE video_id IS NOT NULL) AS total_videos,
			COALESCE(AVG(CASE WHEN type = 'view_complete' THEN dwell_ms END), 0) AS avg_watch_time_ms,
			(SELECT type FROM events WHERE created_at BETWEEN $1 AND $2 GROUP BY type ORDER BY COUNT(*) DESC LIMIT 1) AS top_event_type,
			COUNT(*) AS events_count
		FROM events
		WHERE created_at BETWEEN $1 AND $2`

	stats := &dto.OverallAnalyticsStats{}
	err := r.pg.Pool.QueryRow(ctx, query, from, to).Scan(
		&stats.TotalViews,
		&stats.TotalUsers,
		&stats.TotalVideos,
		&stats.AvgWatchTimeMs,
		&stats.TopEventType,
		&stats.EventsCount,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get overall stats: %w", err)
	}

	return stats, nil
}

func (r *postgresRepository) GetTopVideos(ctx context.Context, from, to time.Time, limit int) ([]*dto.VideoAnalyticsRanking, error) {
	query := `
		SELECT 
			video_id, 
			COUNT(CASE WHEN type = 'view_start' THEN 1 END) AS view_count,
			COUNT(CASE WHEN type = 'like' THEN 1 END) AS like_count,
			COUNT(CASE WHEN type = 'share' THEN 1 END) AS share_count
		FROM events
		WHERE video_id IS NOT NULL AND created_at BETWEEN $1 AND $2
		GROUP BY video_id
		ORDER BY view_count DESC, like_count DESC
		LIMIT $3`

	var rankings []*dto.VideoAnalyticsRanking
	rows, err := r.pg.Pool.Query(ctx, query, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get top videos: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		rank := &dto.VideoAnalyticsRanking{}
		err := rows.Scan(
			&rank.VideoID,
			&rank.ViewCount,
			&rank.LikeCount,
			&rank.ShareCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan video ranking row: %w", err)
		}
		rankings = append(rankings, rank)
	}

	for i, r := range rankings {
		r.Rank = i + 1
	}

	return rankings, nil
}

func (r *postgresRepository) GetTopSearches(ctx context.Context, from, to time.Time, limit int) ([]*dto.SearchAnalyticsRanking, error) {
	query := `
		SELECT 
			query, 
			COUNT(*) AS search_count
		FROM events
		WHERE type = 'search_query' AND query IS NOT NULL AND created_at BETWEEN $1 AND $2
		GROUP BY query
		ORDER BY search_count DESC
		LIMIT $3`

	var rankings []*dto.SearchAnalyticsRanking
	rows, err := r.pg.Pool.Query(ctx, query, from, to, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get top searches: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		rank := &dto.SearchAnalyticsRanking{}
		err := rows.Scan(
			&rank.Query,
			&rank.SearchCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan search ranking row: %w", err)
		}
		rankings = append(rankings, rank)
	}

	for i, r := range rankings {
		r.Rank = i + 1
	}

	return rankings, nil
}

func (r *postgresRepository) DeleteOldEvents(ctx context.Context, days int) (int64, error) {
	return 0, fmt.Errorf("DeleteOldEvents not implemented yet")
}
