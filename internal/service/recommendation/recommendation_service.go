package recommendation

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	eventRepo "github.com/burbble/clip-search/internal/infrastructure/repository/event"
	videoRepo "github.com/burbble/clip-search/internal/infrastructure/repository/video"
	"github.com/burbble/clip-search/pkg/cache"
	"github.com/burbble/clip-search/pkg/logger"
)

const (
	DefaultLimit = 20
	MaxLimit     = 100

	cacheKeyColdStart = "recommendations:cold_start:limit:%d:offset:%d"
	cacheKeyUser      = "recommendations:user:%s:limit:%d:offset:%d"
	cacheTTL          = 10 * time.Minute
)

type recommendationService struct {
	videoRepo videoRepo.Repository
	eventRepo eventRepo.Repository
	cache     cache.Interface
	logger    logger.Interface
}

func NewRecommendationService(
	videoRepo videoRepo.Repository,
	eventRepo eventRepo.Repository,
	cache cache.Interface,
	logger logger.Interface,
) Service {
	return &recommendationService{
		videoRepo: videoRepo,
		eventRepo: eventRepo,
		cache:     cache,
		logger:    logger,
	}
}

func (s *recommendationService) GetPersonalizedRecommendations(ctx context.Context, userID uuid.UUID, limit, offset int, excludeVideoIDs []uuid.UUID) (*dto.RecommendationResult, error) {

	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}
	if offset < 0 {
		offset = 0
	}

	s.logger.Info(ctx, "Getting personalized recommendations",
		zap.String("user_id", userID.String()),
		zap.Int("limit", limit),
		zap.Int("offset", offset),
	)

	cacheKey := fmt.Sprintf(cacheKeyUser, userID.String(), limit, offset)
	var cachedResults dto.RecommendationResult

	cachedData, err := s.cache.Get(ctx, cacheKey)
	if err == nil {
		if err := json.Unmarshal([]byte(cachedData), &cachedResults); err != nil {
			s.logger.Error(ctx, "Failed to unmarshal cached personalized recommendations",
				zap.String("user_id", userID.String()),
				zap.Error(err),
			)
		} else {
			s.logger.Info(ctx, "Returning personalized recommendations from cache", zap.String("user_id", userID.String()))
			return &cachedResults, nil
		}
	} else if err != redis.Nil {
		s.logger.Error(ctx, "Failed to get personalized recommendations from cache",
			zap.String("user_id", userID.String()),
			zap.Error(err),
		)
	}

	userHistory, err := s.eventRepo.GetUserHistory(ctx, userID, limit, 0)
	if err != nil {
		s.logger.Error(ctx, "Failed to get user history for recommendations",
			zap.String("user_id", userID.String()),
			zap.Error(err),
		)

	}

	exclude := make(map[uuid.UUID]struct{})
	for _, event := range userHistory {
		if event.VideoID != nil {
			exclude[*event.VideoID] = struct{}{}
		}
	}
	for _, videoID := range excludeVideoIDs {
		exclude[videoID] = struct{}{}
	}

	popularVideos, _, err := s.videoRepo.GetPopular(ctx, limit*2, 0, 30)
	if err != nil {
		s.logger.Error(ctx, "Failed to get popular videos for personalized recommendations", zap.Error(err))
		return nil, fmt.Errorf("failed to get popular videos: %w", err)
	}

	var recommendedVideos []*entity.Video
	for _, video := range popularVideos {
		if _, found := exclude[video.ID]; !found {
			recommendedVideos = append(recommendedVideos, video)
			if len(recommendedVideos) >= limit {
				break
			}
		}
	}

	if offset > 0 && len(recommendedVideos) > offset {
		recommendedVideos = recommendedVideos[offset:]
	} else if offset > 0 && len(recommendedVideos) <= offset {
		recommendedVideos = []*entity.Video{}
	}

	if len(recommendedVideos) < limit {
		remainingLimit := limit - len(recommendedVideos)
		coldStartVideos, err := s.videoRepo.GetColdStartRecommendations(ctx, remainingLimit)
		if err != nil {
			s.logger.Error(ctx, "Failed to get cold start videos for personalized recommendations fallback", zap.Error(err))
		} else {
			for _, video := range coldStartVideos {
				if _, found := exclude[video.ID]; !found {
					recommendedVideos = append(recommendedVideos, video)
					if len(recommendedVideos) >= limit {
						break
					}
				}
			}
		}
	}

	results := &dto.RecommendationResult{
		Videos:      recommendedVideos,
		Total:       int64(len(recommendedVideos)),
		Limit:       limit,
		Offset:      offset,
		HasNext:     false,
		HasPrevious: offset > 0,
	}

	s.cache.Set(ctx, cacheKey, results, cacheTTL)

	s.logger.Info(ctx, "Personalized recommendations generated",
		zap.String("user_id", userID.String()),
		zap.Int("returned_count", len(recommendedVideos)),
	)

	return results, nil
}

func (s *recommendationService) GetColdStartRecommendations(ctx context.Context, sessionID string, limit, offset int) (*dto.RecommendationResult, error) {

	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}
	if offset < 0 {
		offset = 0
	}

	s.logger.Info(ctx, "Getting cold start recommendations",
		zap.String("session_id", sessionID),
		zap.Int("limit", limit),
		zap.Int("offset", offset),
	)

	cacheKey := fmt.Sprintf(cacheKeyColdStart, limit, offset)
	var cachedResults dto.RecommendationResult

	cachedData, err := s.cache.Get(ctx, cacheKey)
	if err == nil {
		if err := json.Unmarshal([]byte(cachedData), &cachedResults); err != nil {
			s.logger.Error(ctx, "Failed to unmarshal cached cold start recommendations", zap.Error(err))
		} else {
			s.logger.Info(ctx, "Returning cold start recommendations from cache")
			return &cachedResults, nil
		}
	} else if err != redis.Nil {
		s.logger.Error(ctx, "Failed to get cold start recommendations from cache",
			zap.String("session_id", sessionID),
			zap.Error(err),
		)
	}

	videos, err := s.videoRepo.GetColdStartRecommendations(ctx, limit+offset)
	if err != nil {
		s.logger.Error(ctx, "Failed to get cold start recommendations", zap.Error(err))
		return nil, fmt.Errorf("failed to get cold start recommendations: %w", err)
	}

	var paginatedVideos []*entity.Video
	if offset < len(videos) {
		pPaginatedVideos := videos[offset:]
		if len(pPaginatedVideos) > limit {
			paginatedVideos = pPaginatedVideos[:limit]
		} else {
			paginatedVideos = pPaginatedVideos
		}
	} else {
		paginatedVideos = []*entity.Video{}
	}

	results := &dto.RecommendationResult{
		Videos:      paginatedVideos,
		Total:       int64(len(videos)),
		Limit:       limit,
		Offset:      offset,
		HasNext:     len(paginatedVideos) == limit && (offset+limit) < len(videos),
		HasPrevious: offset > 0,
	}

	s.cache.Set(ctx, cacheKey, results, cacheTTL)

	s.logger.Info(ctx, "Cold start recommendations generated",
		zap.String("session_id", sessionID),
		zap.Int("returned_count", len(paginatedVideos)),
	)

	return results, nil
}
