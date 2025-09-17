package event

import (
	"context"
	"time"

	"github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	"github.com/google/uuid"
)

type Service interface {
	CreateEvent(ctx context.Context, req *dto.CreateEventRequest) error
	GetUserHistory(ctx context.Context, userID uuid.UUID, days int, limit int) ([]*entity.Event, error)
	GetSessionActivity(ctx context.Context, sessionID uuid.UUID) ([]*entity.Event, error)
	GetVideoStats(ctx context.Context, videoID uuid.UUID, from, to time.Time) (*dto.VideoAnalyticsStats, error)
	GetOverallStats(ctx context.Context, from, to time.Time) (*dto.OverallAnalyticsStats, error)
}
