package video

import (
	"context"

	dto "github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, video *entity.Video) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Video, error)
	GetPopular(ctx context.Context, limit, offset int, days int) ([]*entity.Video, int64, error)
	GetMostCommented(ctx context.Context, limit, offset int, days int) ([]*entity.Video, int64, error)
	GetRandom(ctx context.Context, limit int) ([]*entity.Video, int64, error)
	Search(ctx context.Context, query string, limit, offset int) ([]*entity.Video, int64, error)
	GetColdStartRecommendations(ctx context.Context, limit int) ([]*entity.Video, error)
	Update(ctx context.Context, video *entity.Video) error
	UpdateStatistics(ctx context.Context, videoID uuid.UUID, stats dto.VideoAnalyticsStats) error
	Delete(ctx context.Context, videoID uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]*entity.Video, error)
	Count(ctx context.Context) (int64, error)
	GetByUploader(ctx context.Context, uploaderID uuid.UUID, limit, offset int) ([]*entity.Video, error)
	GetByCategory(ctx context.Context, categoryID int, limit, offset int) ([]*entity.Video, error)
}
