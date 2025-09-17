package search

import (
	"context"

	"github.com/burbble/clip-search/internal/domain/dto"
)

type Service interface {
	SearchVideos(ctx context.Context, query string, limit, offset int) (*dto.SearchResults, error)
}
