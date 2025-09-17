package video

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	videoRepo "github.com/burbble/clip-search/internal/infrastructure/repository/video"
	analyticsService "github.com/burbble/clip-search/internal/service/analytics"
	categoryService "github.com/burbble/clip-search/internal/service/category"
	"github.com/burbble/clip-search/pkg/logger"
)

type Handler struct {
	videoRepo        videoRepo.Repository
	analyticsService analyticsService.Service
	categoryService  categoryService.Service
	validator        *validator.Validate
	logger           logger.Interface
}

func NewVideoHandler(
	videoRepo videoRepo.Repository,
	analyticsService analyticsService.Service,
	categoryService categoryService.Service,
	validator *validator.Validate,
	logger logger.Interface,
) *Handler {
	return &Handler{
		videoRepo:        videoRepo,
		analyticsService: analyticsService,
		categoryService:  categoryService,
		validator:        validator,
		logger:           logger,
	}
}

// @Summary Get video feed
// @Description Retrieve a feed of videos based on type, limit, and offset
// @Tags videos
// @Accept json
// @Produce json
// @Param type query string false "Feed type (popular, commented, random)" Enums(popular, commented, random) default(popular)
// @Param limit query int false "Number of videos to return (1-100)" minimum(1) maximum(100) default(20)
// @Param offset query int false "Offset for pagination" minimum(0) default(0)
// @Success 200 {object} dto.FeedResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /videos/feed [get]
func (h *Handler) GetVideoFeed(c *gin.Context) {
	ctx := c.Request.Context()

	var req dto.GetFeedRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.logger.Warn(ctx, "Invalid feed request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid feed parameters"})
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		h.logger.Warn(ctx, "Feed request validation failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var videos []*entity.Video
	var total int64
	var repositoryErr error
	switch req.Type {
	case dto.FeedTypePopular:
		videos, total, repositoryErr = h.videoRepo.GetPopular(ctx, req.Limit, req.Offset, 7)
	case dto.FeedTypeCommented:
		videos, total, repositoryErr = h.videoRepo.GetMostCommented(ctx, req.Limit, req.Offset, 7)
	case dto.FeedTypeRandom:
		videos, total, repositoryErr = h.videoRepo.GetRandom(ctx, req.Limit)
	}

	if repositoryErr != nil {
		h.logger.Error(ctx, "Failed to get video feed", zap.Error(repositoryErr))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get video feed"})
		return
	}

	videoResponses := h.convertVideosToResponses(ctx, videos)

	response := &dto.FeedResponse{
		Videos:   videoResponses,
		Total:    total,
		HasNext:  int64(len(videos)) == total && total > 0,
		FeedType: string(req.Type),
	}

	c.JSON(http.StatusOK, response)
}

// @Summary Get video by ID
// @Description Retrieve video details by its ID
// @Tags videos
// @Produce json
// @Param id path string true "Video ID (UUID)"
// @Success 200 {object} dto.VideoDetailResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /videos/{id} [get]
func (h *Handler) GetVideoByID(c *gin.Context) {
	ctx := c.Request.Context()

	videoIDStr := c.Param("id")
	if videoIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Video ID is required"})
		return
	}

	videoID, err := uuid.Parse(videoIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid video ID format"})
		return
	}

	video, err := h.videoRepo.GetByID(ctx, videoID)
	if err != nil {
		h.logger.Error(ctx, "Failed to get video by ID", zap.Error(err))

		if err.Error() != "" && (err.Error() == "video not found" ||
			len(err.Error()) > 9 && err.Error()[len(err.Error())-9:] == "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get video"})
		return
	}

	response := h.convertVideoToDetailResponse(ctx, video)
	c.JSON(http.StatusOK, response)
}

func (h *Handler) convertVideosToResponses(ctx context.Context, videos []*entity.Video) []*dto.VideoResponse {
	responses := make([]*dto.VideoResponse, 0, len(videos))

	for _, video := range videos {

		uploader, err := h.analyticsService.GetUserByID(ctx, video.UploaderID)
		if err != nil {
			h.logger.Warn(ctx, "Failed to load uploader for video",
				zap.String("videoID", video.ID.String()),
				zap.Error(err),
			)

		}

		response := &dto.VideoResponse{
			ID:           video.ID,
			Title:        video.Title,
			Description:  video.Description,
			ThumbnailURL: video.ThumbnailURL,
			Duration:     video.Duration,
			Uploader:     h.convertUserToUploaderResponse(uploader),
			Category:     h.loadCategory(ctx, video.CategoryID),
			Stats:        h.convertVideoToStatsResponse(video),
		}

		responses = append(responses, response)
	}

	return responses
}

func (h *Handler) convertVideoToDetailResponse(ctx context.Context, video *entity.Video) *dto.VideoDetailResponse {

	uploader, err := h.analyticsService.GetUserByID(ctx, video.UploaderID)
	if err != nil {
		h.logger.Warn(ctx, "Failed to load uploader",
			zap.String("uploaderID", video.UploaderID.String()),
			zap.Error(err),
		)
	}

	return &dto.VideoDetailResponse{
		ID:           video.ID,
		Title:        video.Title,
		Description:  video.Description,
		VideoURL:     video.VideoURL,
		ThumbnailURL: video.ThumbnailURL,
		Duration:     video.Duration,
		Tags:         video.Tags,
		Language:     video.Language,
		Uploader:     h.convertUserToUploaderResponse(uploader),
		Category:     h.loadCategory(ctx, video.CategoryID),
		Stats:        h.convertVideoToStatsResponse(video),
	}
}

func (h *Handler) convertUserToUploaderResponse(user *entity.User) *dto.UploaderResponse {
	if user == nil {
		return nil
	}

	fullName := ""
	if user.FullName != nil {
		fullName = *user.FullName
	}

	return &dto.UploaderResponse{
		ID:       user.ID,
		Username: user.Username,
		FullName: fullName,
	}
}

func (h *Handler) convertVideoToStatsResponse(video *entity.Video) *dto.VideoStatsResponse {
	var avgWatchTimeInt *int
	if video.AvgWatchTime > 0 {
		val := int(video.AvgWatchTime)
		avgWatchTimeInt = &val
	}

	var ctrFloat *float64
	if video.ClickThroughRate > 0 {
		ctrFloat = &video.ClickThroughRate
	}

	return &dto.VideoStatsResponse{
		ViewCount:        video.ViewCount,
		LikeCount:        video.LikeCount,
		DislikeCount:     video.DislikeCount,
		CommentCount:     video.CommentCount,
		ShareCount:       video.ShareCount,
		AvgWatchTime:     avgWatchTimeInt,
		ClickThroughRate: ctrFloat,
	}
}

func (h *Handler) loadCategory(ctx context.Context, categoryID int) *dto.CategoryResponse {
	if categoryID == 0 {
		return nil
	}

	category, err := h.categoryService.GetByID(ctx, categoryID)
	if err != nil {
		h.logger.Warn(ctx, "Failed to load category for video",
			zap.Int("categoryID", categoryID),
			zap.Error(err),
		)
		return nil
	}

	return &dto.CategoryResponse{
		ID:   category.ID,
		Name: category.Name,
		Slug: category.Slug,
	}
}
