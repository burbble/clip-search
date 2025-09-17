package dto

import (
	"github.com/burbble/clip-search/internal/domain/entity"
)

type RecommendationResult struct {
	Videos      []*entity.Video `json:"videos"`
	Total       int64           `json:"total"`
	Limit       int             `json:"limit"`
	Offset      int             `json:"offset"`
	HasNext     bool            `json:"has_next"`
	HasPrevious bool            `json:"has_previous"`
}
