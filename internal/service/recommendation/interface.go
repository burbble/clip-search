package recommendation

import (
	"context"

	"github.com/burbble/clip-search/internal/domain/dto"
	"github.com/google/uuid"
)

type Service interface {
	GetPersonalizedRecommendations(ctx context.Context, userID uuid.UUID, limit, offset int, excludeVideoIDs []uuid.UUID) (*dto.RecommendationResult, error)
	GetColdStartRecommendations(ctx context.Context, sessionID string, limit, offset int) (*dto.RecommendationResult, error)
}
