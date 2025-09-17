package event

import (
	"context"
	"time"

	analytics "github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, event *entity.Event) error
	CreateBatch(ctx context.Context, events []*entity.Event) (createdCount int, skippedCount int, err error)
	GetByEventID(ctx context.Context, eventID uuid.UUID) (*entity.Event, error)
	Exists(ctx context.Context, eventID uuid.UUID) (bool, error)
	GetUserHistory(ctx context.Context, userID uuid.UUID, days int, limit int) ([]*entity.Event, error)
	GetSessionActivity(ctx context.Context, sessionID uuid.UUID) ([]*entity.Event, error)
	GetVideoEvents(ctx context.Context, videoID uuid.UUID, limit, offset int) ([]*entity.Event, error)
	GetSearchQueries(ctx context.Context, from, to time.Time, limit, offset int) ([]*entity.Event, error)
	GetVideoStats(ctx context.Context, videoID uuid.UUID, from, to time.Time) (*analytics.VideoAnalyticsStats, error)
	GetOverallStats(ctx context.Context, from, to time.Time) (*analytics.OverallAnalyticsStats, error)
	GetTopVideos(ctx context.Context, from, to time.Time, limit int) ([]*analytics.VideoAnalyticsRanking, error)
	GetTopSearches(ctx context.Context, from, to time.Time, limit int) ([]*analytics.SearchAnalyticsRanking, error)
	DeleteOldEvents(ctx context.Context, days int) (int64, error)
}
