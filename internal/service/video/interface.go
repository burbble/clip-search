package video

import (
	"context"

	dto "github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	"github.com/google/uuid"
)

type Service interface {
	GetPopularVideos(ctx context.Context, limit, offset int, days int) ([]*entity.Video, int64, error)
	GetMostCommentedVideos(ctx context.Context, limit, offset int, days int) ([]*entity.Video, int64, error)
	GetRandomVideos(ctx context.Context, limit int) ([]*entity.Video, int64, error)
	GetVideoByID(ctx context.Context, videoID uuid.UUID) (*entity.Video, error)
	UpdateVideoStatistics(ctx context.Context, videoID uuid.UUID, stats dto.VideoAnalyticsStats) error
}
