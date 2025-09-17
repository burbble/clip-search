package recommendation

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	domainErrors "github.com/burbble/clip-search/internal/domain/errors"
	userRepo "github.com/burbble/clip-search/internal/infrastructure/repository/user"
	"github.com/burbble/clip-search/internal/interfaces/http/response"
	recommendationService "github.com/burbble/clip-search/internal/service/recommendation"
	"github.com/burbble/clip-search/pkg/logger"
)

type Handler struct {
	recommendationService recommendationService.Service
	userRepo              userRepo.Repository
	validator             *validator.Validate
	logger                logger.Interface
}

func NewRecommendationHandler(
	recommendationService recommendationService.Service,
	userRepo userRepo.Repository,
	validator *validator.Validate,
	logger logger.Interface,
) *Handler {
	return &Handler{
		recommendationService: recommendationService,
		userRepo:              userRepo,
		validator:             validator,
		logger:                logger,
	}
}

// @Summary Get video recommendations
// @Description Retrieve personalized or cold-start video recommendations
// @Tags recommendations
// @Produce json
// @Param user_id query string false "User ID for personalized recommendations (UUID)"
// @Param session_id query string false "Session ID for cold-start recommendations"
// @Param limit query int false "Number of recommendations to return (default 20)" minimum(1) maximum(100)
// @Param offset query int false "Offset for pagination (default 0)" minimum(0)
// @Success 200 {object} response.Response{data=[]RecommendationsResponse} "Recommendations with pagination info"
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /recommendations [get]
func (h *Handler) GetRecommendations(c *gin.Context) {
	ctx := c.Request.Context()

	var req GetRecommendationsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.logger.Warn(ctx, "Invalid recommendation request (common params)",
			zap.Error(err),
			zap.String("raw_query", c.Request.URL.RawQuery),
		)
		response.Error(c, err)
		return
	}

	userIDStr := c.Query("user_id")
	sessionID := c.Query("session_id")

	var userID *uuid.UUID
	if userIDStr != "" {
		parsedUUID, err := uuid.Parse(userIDStr)
		if err != nil {
			h.logger.Warn(ctx, "Invalid user_id format",
				zap.String("user_id", userIDStr),
				zap.Error(err),
			)
			response.Error(c, domainErrors.NewValidationError("Invalid user_id format"))
			return
		}
		userID = &parsedUUID
	}

	if userID == nil && sessionID == "" {
		h.logger.Warn(ctx, "Both user_id and session_id are missing for recommendations")
		response.Error(c, domainErrors.NewValidationError("Missing user_id or session_id"))
		return
	}

	if userID != nil && sessionID != "" {
		h.logger.Warn(ctx, "Both user_id and session_id provided, prioritizing user_id")
	}

	if req.Limit == 0 {
		req.Limit = 20
	}

	var (
		videos *dto.RecommendationResult
		err    error
	)

	if userID != nil {
		h.logger.Info(ctx, "Getting personalized recommendations",
			zap.String("user_id", userID.String()),
			zap.Int("limit", req.Limit),
			zap.Int("offset", req.Offset),
		)
		videos, err = h.recommendationService.GetPersonalizedRecommendations(ctx, *userID, req.Limit, req.Offset, nil)
	} else if sessionID != "" {
		h.logger.Info(ctx, "Getting cold start recommendations",
			zap.String("session_id", sessionID),
			zap.Int("limit", req.Limit),
			zap.Int("offset", req.Offset),
		)
		videos, err = h.recommendationService.GetColdStartRecommendations(ctx, sessionID, req.Limit, req.Offset)
	}

	if err != nil {
		h.logger.Error(ctx, "Failed to get recommendations", zap.Error(err))
		response.Error(c, err)
		return
	}

	recommendationsResponse, err := h.convertToRecommendationsResponse(c, videos)
	if err != nil {
		h.logger.Error(ctx, "Failed to convert recommendations results", zap.Error(err))
		response.Error(c, err)
		return
	}

	response.SuccessWithPagination(c, recommendationsResponse.Videos, &response.Pagination{
		Limit:  recommendationsResponse.Limit,
		Offset: recommendationsResponse.Offset,
		Total:  int(recommendationsResponse.Total),
	})
}

func (h *Handler) convertToRecommendationsResponse(c *gin.Context, results *dto.RecommendationResult) (*RecommendationsResponse, error) {
	ctx := c.Request.Context()
	videoResponses := make([]VideoResponse, 0, len(results.Videos))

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

	return &RecommendationsResponse{
		Videos:      videoResponses,
		Total:       results.Total,
		Limit:       results.Limit,
		Offset:      results.Offset,
		HasNext:     results.HasNext,
		HasPrevious: results.HasPrevious,
	}, nil
}

func (h *Handler) convertVideoToResponse(c *gin.Context, video *entity.Video) (*VideoResponse, error) {
	ctx := c.Request.Context()

	uploader, err := h.userRepo.GetByID(ctx, video.UploaderID)
	if err != nil {
		h.logger.Warn(ctx, "Failed to get uploader info",
			zap.String("uploader_id", video.UploaderID.String()),
			zap.Error(err),
		)

	}

	var uploaderResponse *UploaderResponse
	if uploader != nil {
		fullName := ""
		if uploader.FullName != nil {
			fullName = *uploader.FullName
		}
		uploaderResponse = &UploaderResponse{
			ID:       uploader.ID,
			Username: uploader.Username,
			FullName: fullName,
		}
	}

	var categoryResponse *CategoryResponse

	var categoryInt *int
	if video.CategoryID != 0 {
		categoryInt = &video.CategoryID
	}

	var avgWatchTimeInt *int
	if video.AvgWatchTime > 0 {
		avgWatchTimeVal := int(video.AvgWatchTime)
		avgWatchTimeInt = &avgWatchTimeVal
	}

	var ctrFloat *float64
	if video.ClickThroughRate > 0 {
		ctrFloat = &video.ClickThroughRate
	}

	publishedAt := time.Time{}
	if video.PublishedAt != nil {
		publishedAt = *video.PublishedAt
	}

	return &VideoResponse{
		ID:           video.ID,
		Title:        video.Title,
		Description:  video.Description,
		ThumbnailURL: video.ThumbnailURL,
		Duration:     video.Duration,
		UploaderID:   video.UploaderID,
		CategoryID:   categoryInt,
		ViewCount:    video.ViewCount,
		LikeCount:    video.LikeCount,
		CommentCount: video.CommentCount,
		Tags:         video.Tags,
		Language:     video.Language,
		PublishedAt:  publishedAt,
		CreatedAt:    video.CreatedAt,
		Stats: VideoStatsResponse{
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
