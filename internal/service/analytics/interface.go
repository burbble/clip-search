package analytics

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
)

type Service interface {
	GetOverviewStats(ctx context.Context, from, to time.Time) (*dto.OverviewStatsResponse, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
}
