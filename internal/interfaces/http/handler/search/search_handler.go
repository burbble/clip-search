package search

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"

	"github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	"github.com/burbble/clip-search/internal/interfaces/http/response"
	analyticsService "github.com/burbble/clip-search/internal/service/analytics"
	searchService "github.com/burbble/clip-search/internal/service/search"
	"github.com/burbble/clip-search/pkg/logger"
	"github.com/google/uuid"
)

type Handler struct {
	searchService    searchService.Service
	analyticsService analyticsService.Service
	validator        *validator.Validate
	logger           logger.Interface
}

func NewSearchHandler(
	searchService searchService.Service,
	analyticsService analyticsService.Service,
	validator *validator.Validate,
	logger logger.Interface,
) *Handler {
	return &Handler{
		searchService:    searchService,
		analyticsService: analyticsService,
		validator:        validator,
		logger:           logger,
	}
}

// @Summary Search for videos
// @Description Search for videos based on a query string
// @Tags search
// @Produce json
// @Param query query string true "Search query string"
// @Param limit query int false "Number of search results to return (default 20)" minimum(1) maximum(100)
// @Param offset query int false "Offset for pagination (default 0)" minimum(0)
// @Success 200 {object} dto.SearchResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /search [get]
func (h *Handler) SearchVideos(c *gin.Context) {
	ctx := c.Request.Context()

	var req dto.SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.logger.Warn(ctx, "Invalid search request", zap.Error(err))
		response.Error(c, err)
		return
	}

	if err := h.validator.Struct(req); err != nil {
		h.logger.Warn(ctx, "Search request validation failed", zap.Error(err))
		response.Error(c, err)
		return
	}

	if req.Limit == 0 {
		req.Limit = 20
	}

	h.logger.Info(ctx, "Processing search request",
		zap.String("query", req.Query),
		zap.Int("limit", req.Limit),
		zap.Int("offset", req.Offset),
	)

	results, err := h.searchService.SearchVideos(ctx, req.Query, req.Limit, req.Offset)
	if err != nil {
		h.logger.Error(ctx, "Failed to search videos", zap.Error(err))
		response.Error(c, err)
		return
	}

	searchResponse, err := h.convertToSearchResponse(c, results)
	if err != nil {
		h.logger.Error(ctx, "Failed to convert search results", zap.Error(err))
		response.Error(c, err)
		return
	}

	response.Success(c, searchResponse)
}

func (h *Handler) convertToSearchResponse(c *gin.Context, results *dto.SearchResults) (*dto.SearchResponse, error) {
	ctx := c.Request.Context()
	videoResponses := make([]dto.VideoResponse, 0, len(results.Videos))

	for _, video := range results.Videos {
		videoResponse, err := h.convertVideoToResponse(c, video)
		if err != nil {
			h.logger.Error(ctx, "Failed to convert video to response",
				zap.String("video_id", video.ID.String()),
				zap.Error(err),
			)
			continue
		}
		videoResponses = append(videoResponses, *videoResponse)
	}

	return &dto.SearchResponse{
		Videos:      videoResponses,
		Total:       results.Total,
		Query:       results.Query,
		Limit:       results.Limit,
		Offset:      results.Offset,
		HasNext:     results.HasNext,
		HasPrevious: results.HasPrevious,
	}, nil
}

func (h *Handler) convertVideoToResponse(c *gin.Context, video *entity.Video) (*dto.VideoResponse, error) {
	ctx := c.Request.Context()

	uploader, err := h.analyticsService.GetUserByID(ctx, video.UploaderID)
	if err != nil {
		h.logger.Warn(ctx, "Failed to get uploader info",
			zap.String("uploader_id", video.UploaderID.String()),
			zap.Error(err),
		)

	}

	var uploaderResponse *dto.UploaderResponse
	if uploader != nil {
		fullName := ""
		if uploader.FullName != nil {
			fullName = *uploader.FullName
		}
		uploaderResponse = &dto.UploaderResponse{
			ID:       uploader.ID,
			Username: uploader.Username,
			FullName: fullName,
		}
	}

	var categoryResponse *dto.CategoryResponse

	var categoryUUID *uuid.UUID = nil

	var avgWatchTimeInt *int
	if video.AvgWatchTime > 0 {
		avgWatchTimeVal := int(video.AvgWatchTime)
		avgWatchTimeInt = &avgWatchTimeVal
	}

	var ctrFloat *float64
	if video.ClickThroughRate > 0 {
		ctrFloat = &video.ClickThroughRate
	}

	publishedAt := video.CreatedAt
	if video.PublishedAt != nil {
		publishedAt = *video.PublishedAt
	}

	return &dto.VideoResponse{
		ID:           video.ID,
		Title:        video.Title,
		Description:  video.Description,
		ThumbnailURL: video.ThumbnailURL,
		Duration:     video.Duration,
		UploaderID:   video.UploaderID,
		CategoryID:   categoryUUID,
		ViewCount:    video.ViewCount,
		LikeCount:    video.LikeCount,
		CommentCount: video.CommentCount,
		Tags:         video.Tags,
		Language:     video.Language,
		PublishedAt:  publishedAt,
		CreatedAt:    video.CreatedAt,
		Stats: &dto.VideoStatsResponse{
			ViewCount:        video.ViewCount,
			LikeCount:        video.LikeCount,
			DislikeCount:     video.DislikeCount,
			CommentCount:     video.CommentCount,
			ShareCount:       video.ShareCount,
			AvgWatchTime:     avgWatchTimeInt,
			ClickThroughRate: ctrFloat,
		},
		Uploader: uploaderResponse,
		Category: categoryResponse,
	}, nil
}
