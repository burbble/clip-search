package analytics

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	eventRepo "github.com/burbble/clip-search/internal/infrastructure/repository/event"
	userRepo "github.com/burbble/clip-search/internal/infrastructure/repository/user"
	videoRepo "github.com/burbble/clip-search/internal/infrastructure/repository/video"
	"github.com/burbble/clip-search/pkg/logger"
	"github.com/google/uuid"
)

type analyticsService struct {
	eventRepo eventRepo.Repository
	videoRepo videoRepo.Repository
	userRepo  userRepo.Repository
	logger    logger.Interface
}

func NewAnalyticsService(
	eventRepo eventRepo.Repository,
	videoRepo videoRepo.Repository,
	userRepo userRepo.Repository,
	logger logger.Interface,
) Service {
	return &analyticsService{
		eventRepo: eventRepo,
		videoRepo: videoRepo,
		userRepo:  userRepo,
		logger:    logger,
	}
}

func (s *analyticsService) GetOverviewStats(ctx context.Context, from, to time.Time) (*dto.OverviewStatsResponse, error) {
	s.logger.Info(ctx, "Getting overall analytics stats",
		zap.String("from", from.Format(time.RFC3339)),
		zap.String("to", to.Format(time.RFC3339)),
	)

	overallStats, err := s.eventRepo.GetOverallStats(ctx, from, to)
	if err != nil {
		s.logger.Error(ctx, "Failed to get overall stats from event repository", zap.Error(err))
		return nil, fmt.Errorf("failed to get overall stats: %w", err)
	}

	topVideosRepo, err := s.eventRepo.GetTopVideos(ctx, from, to, 10)
	if err != nil {
		s.logger.Error(ctx, "Failed to get top videos from event repository", zap.Error(err))
		return nil, fmt.Errorf("failed to get top videos: %w", err)
	}

	topSearchesRepo, err := s.eventRepo.GetTopSearches(ctx, from, to, 10)
	if err != nil {
		s.logger.Error(ctx, "Failed to get top searches from event repository", zap.Error(err))
		return nil, fmt.Errorf("failed to get top searches: %w", err)
	}

	totalVideos, err := s.videoRepo.Count(ctx)
	if err != nil {
		s.logger.Error(ctx, "Failed to get total video count from video repository", zap.Error(err))
		totalVideos = 0
	}

	totalUsers, err := s.userRepo.Count(ctx)
	if err != nil {
		s.logger.Error(ctx, "Failed to get total user count from user repository", zap.Error(err))
		totalUsers = 0
	}

	overallResponse := &dto.OverallStatsDetailResponse{
		TotalViews:     overallStats.TotalViews,
		TotalUsers:     overallStats.TotalUsers,
		TotalVideos:    overallStats.TotalVideos,
		AvgWatchTimeMs: overallStats.AvgWatchTimeMs,
		TopEventType:   overallStats.TopEventType,
		EventsCount:    overallStats.EventsCount,
	}

	topVideosDTO := make([]*dto.VideoRankingResponse, len(topVideosRepo))
	for i, v := range topVideosRepo {
		topVideosDTO[i] = &dto.VideoRankingResponse{
			VideoID:    v.VideoID,
			ViewCount:  v.ViewCount,
			LikeCount:  v.LikeCount,
			ShareCount: v.ShareCount,
			Rank:       v.Rank,
		}
	}

	topSearchesDTO := make([]*dto.SearchRankingResponse, len(topSearchesRepo))
	for i, s := range topSearchesRepo {
		topSearchesDTO[i] = &dto.SearchRankingResponse{
			Query:       s.Query,
			SearchCount: s.SearchCount,
			Rank:        s.Rank,
		}
	}

	response := &dto.OverviewStatsResponse{
		Overall:     overallResponse,
		TopVideos:   topVideosDTO,
		TopSearches: topSearchesDTO,
		TotalVideos: totalVideos,
		TotalUsers:  totalUsers,
	}

	s.logger.Info(ctx, "Overall analytics stats generated successfully",
		zap.Int64("total_views", overallStats.TotalViews),
		zap.Int64("total_videos", totalVideos),
		zap.Int64("total_users", totalUsers),
	)

	return response, nil
}

func (s *analyticsService) GetUserByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.Error(ctx, "Failed to get user from user repository", zap.Error(err), zap.String("user_id", id.String()))
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	return user, nil
}
