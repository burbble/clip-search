package search

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/burbble/clip-search/internal/domain/dto"
	videoRepo "github.com/burbble/clip-search/internal/infrastructure/repository/video"
	"github.com/burbble/clip-search/pkg/logger"
)

const (
	DefaultLimit = 20
	MaxLimit     = 100
)

type searchService struct {
	videoRepo videoRepo.Repository
	logger    logger.Interface
}

func NewSearchService(
	videoRepo videoRepo.Repository,
	logger logger.Interface,
) Service {
	return &searchService{
		videoRepo: videoRepo,
		logger:    logger,
	}
}

func (s *searchService) SearchVideos(ctx context.Context, query string, limit, offset int) (*dto.SearchResults, error) {

	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}
	if offset < 0 {
		offset = 0
	}

	s.logger.Info(ctx, "Searching videos",
		zap.String("query", query),
		zap.Int("limit", limit),
		zap.Int("offset", offset),
	)

	videos, total, err := s.videoRepo.Search(ctx, query, limit, offset)
	if err != nil {
		s.logger.Error(ctx, "Failed to search videos",
			zap.String("query", query),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to search videos: %w", err)
	}

	hasNext := int64(offset+limit) < total
	hasPrevious := offset > 0

	results := &dto.SearchResults{
		Videos:      videos,
		Total:       total,
		Query:       query,
		Limit:       limit,
		Offset:      offset,
		HasNext:     hasNext,
		HasPrevious: hasPrevious,
	}

	s.logger.Info(ctx, "Search completed",
		zap.String("query", query),
		zap.Int64("total_results", total),
		zap.Int("returned_count", len(videos)),
	)

	return results, nil
}
