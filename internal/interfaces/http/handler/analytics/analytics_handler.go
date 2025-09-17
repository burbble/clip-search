package analytics

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"

	"github.com/burbble/clip-search/internal/domain/dto"
	domainErrors "github.com/burbble/clip-search/internal/domain/errors"
	"github.com/burbble/clip-search/internal/interfaces/http/response"
	analyticsService "github.com/burbble/clip-search/internal/service/analytics"
	"github.com/burbble/clip-search/pkg/logger"
)

type Handler struct {
	analyticsService analyticsService.Service
	validator        *validator.Validate
	logger           logger.Interface
}

func NewAnalyticsHandler(
	analyticsService analyticsService.Service,
	validator *validator.Validate,
	logger logger.Interface,
) *Handler {
	return &Handler{
		analyticsService: analyticsService,
		validator:        validator,
		logger:           logger,
	}
}

// @Summary Get overall analytics statistics
// @Description Retrieve overview statistics for a given time range
// @Tags analytics
// @Produce json
// @Security Bearer
// @Param from query string false "Start date for the statistics (RFC3339 format)"
// @Param to query string false "End date for the statistics (RFC3339 format)"
// @Success 200 {object} response.Response{data=dto.OverviewStatsResponse}
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /stats/overview [get]
func (h *Handler) GetOverviewStats(c *gin.Context) {
	ctx := c.Request.Context()

	var req dto.GetOverviewStatsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		h.logger.Warn(ctx, "Invalid overview stats request", zap.Error(err))
		response.Error(c, err)
		return
	}

	from := time.Now().AddDate(0, 0, -30)
	if req.From != nil {
		from = *req.From
	}

	to := time.Now()
	if req.To != nil {
		to = *req.To
	}

	if from.After(to) {
		h.logger.Warn(ctx, "Invalid date range: 'from' cannot be after 'to'")
		response.Error(c, domainErrors.NewValidationError("Invalid date range: 'from' cannot be after 'to'"))
		return
	}

	h.logger.Info(ctx, "Getting overview stats",
		zap.String("from", from.Format(time.RFC3339)),
		zap.String("to", to.Format(time.RFC3339)),
	)

	overview, err := h.analyticsService.GetOverviewStats(ctx, from, to)
	if err != nil {
		h.logger.Error(ctx, "Failed to get overview stats", zap.Error(err))
		response.Error(c, err)
		return
	}

	overviewResponse := h.convertToOverviewStatsResponse(overview)

	response.Success(c, overviewResponse)
}

func (h *Handler) convertToOverviewStatsResponse(overview *dto.OverviewStatsResponse) *dto.OverviewStatsResponse {
	overall := &dto.OverallStatsDetailResponse{
		TotalViews:     overview.Overall.TotalViews,
		TotalUsers:     overview.Overall.TotalUsers,
		TotalVideos:    overview.Overall.TotalVideos,
		AvgWatchTimeMs: overview.Overall.AvgWatchTimeMs,
		TopEventType:   overview.Overall.TopEventType,
		EventsCount:    overview.Overall.EventsCount,
	}

	topVideos := make([]*dto.VideoRankingResponse, len(overview.TopVideos))
	for i, v := range overview.TopVideos {
		topVideos[i] = &dto.VideoRankingResponse{
			VideoID:    v.VideoID,
			ViewCount:  v.ViewCount,
			LikeCount:  v.LikeCount,
			ShareCount: v.ShareCount,
			Rank:       v.Rank,
		}
	}

	topSearches := make([]*dto.SearchRankingResponse, len(overview.TopSearches))
	for i, s := range overview.TopSearches {
		topSearches[i] = &dto.SearchRankingResponse{
			Query:       s.Query,
			SearchCount: s.SearchCount,
			Rank:        s.Rank,
		}
	}

	return &dto.OverviewStatsResponse{
		Overall:     overall,
		TopVideos:   topVideos,
		TopSearches: topSearches,
		TotalVideos: overview.TotalVideos,
		TotalUsers:  overview.TotalUsers,
	}
}
