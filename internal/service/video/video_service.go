package video

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"

	dto "github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	videoRepo "github.com/burbble/clip-search/internal/infrastructure/repository/video"
	"github.com/burbble/clip-search/pkg/logger"
)

type videoService struct {
	videoRepo videoRepo.Repository
	logger    logger.Interface
}

func NewVideoService(
	videoRepo videoRepo.Repository,
	logger logger.Interface,
) Service {
	return &videoService{
		videoRepo: videoRepo,
		logger:    logger,
	}
}

func (s *videoService) GetPopularVideos(ctx context.Context, limit, offset int, days int) ([]*entity.Video, int64, error) {

	if limit <= 0 || limit > 100 {
		limit = 20
	}

	videos, total, err := s.videoRepo.GetPopular(ctx, limit, offset, days)
	if err != nil {
		s.logger.Error(ctx, "Failed to get popular videos", zap.Error(err))
		return nil, 0, fmt.Errorf("failed to get popular videos: %w", err)
	}

	return videos, total, nil
}

func (s *videoService) GetMostCommentedVideos(ctx context.Context, limit, offset int, days int) ([]*entity.Video, int64, error) {

	if limit <= 0 || limit > 100 {
		limit = 20
	}

	videos, total, err := s.videoRepo.GetMostCommented(ctx, limit, offset, days)
	if err != nil {
		s.logger.Error(ctx, "Failed to get most commented videos", zap.Error(err))
		return nil, 0, fmt.Errorf("failed to get most commented videos: %w", err)
	}

	return videos, total, nil
}

func (s *videoService) GetRandomVideos(ctx context.Context, limit int) ([]*entity.Video, int64, error) {

	if limit <= 0 || limit > 100 {
		limit = 20
	}

	videos, total, err := s.videoRepo.GetRandom(ctx, limit)
	if err != nil {
		s.logger.Error(ctx, "Failed to get random videos", zap.Error(err))
		return nil, 0, fmt.Errorf("failed to get random videos: %w", err)
	}

	return videos, total, nil
}

func (s *videoService) GetVideoByID(ctx context.Context, videoID uuid.UUID) (*entity.Video, error) {
	video, err := s.videoRepo.GetByID(ctx, videoID)
	if err != nil {
		s.logger.Error(ctx, "Failed to get video by ID",
			zap.String("videoID", videoID.String()),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get video: %w", err)
	}

	return video, nil
}

func (s *videoService) UpdateVideoStatistics(ctx context.Context, videoID uuid.UUID, stats dto.VideoAnalyticsStats) error {
	err := s.videoRepo.UpdateStatistics(ctx, videoID, stats)
	if err != nil {
		s.logger.Error(ctx, "Failed to update video statistics",
			zap.String("videoID", videoID.String()),
			zap.Error(err),
		)
		return fmt.Errorf("failed to update video statistics: %w", err)
	}

	return nil
}
