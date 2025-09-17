package event

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	"github.com/burbble/clip-search/internal/interfaces/http/response"
	eventService "github.com/burbble/clip-search/internal/service/event"
	"github.com/burbble/clip-search/pkg/logger"
)

type Handler struct {
	eventService eventService.Service
	validator    *validator.Validate
	logger       logger.Interface
}

func NewEventHandler(
	eventService eventService.Service,
	validator *validator.Validate,
	logger logger.Interface,
) *Handler {
	return &Handler{
		eventService: eventService,
		validator:    validator,
		logger:       logger,
	}
}

// @Summary Create a single event
// @Description Record a single user event
// @Tags events
// @Accept json
// @Produce json
// @Param request body dto.CreateEventRequest true "Event creation data"
// @Success 201 {object} response.Response{data=dto.CreateEventResponse}
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /events [post]
func (h *Handler) CreateEvent(c *gin.Context) {
	ctx := c.Request.Context()

	var req dto.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn(ctx, "Invalid JSON in event request", zap.Error(err))
		response.Error(c, errors.New("invalid JSON format"))
		return
	}

	if err := h.validator.Struct(&req); err != nil {
		h.logger.Warn(ctx, "Event validation failed",
			zap.String("eventID", req.EventID),
			zap.Error(err),
		)
		response.Error(c, err)
		return
	}

	serviceReq := h.handlerToServiceRequest(&req)

	err := h.eventService.CreateEvent(ctx, serviceReq)
	if err != nil {
		h.logger.Error(ctx, "Failed to create event",
			zap.String("eventID", req.EventID),
			zap.Error(err),
		)
		response.Error(c, errors.New("failed to create event"))
		return
	}

	eventResponse := &dto.CreateEventResponse{
		Success: true,
		EventID: req.EventID,
		Message: "Event created successfully",
	}

	c.JSON(http.StatusCreated, response.Response{Data: eventResponse})
}

// @Summary Get user event history
// @Description Retrieve a user's event history for a specified number of days
// @Tags events
// @Produce json
// @Param user_id path string true "User ID (UUID)"
// @Param days query int false "Number of days to retrieve history for (default 30)" minimum(1)
// @Param limit query int false "Number of events to return (default 100)" minimum(1) maximum(1000)
// @Success 200 {object} dto.UserHistoryResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /events/users/{user_id}/history [get]
func (h *Handler) GetUserHistory(c *gin.Context) {
	ctx := c.Request.Context()

	userIDStr := c.Param("user_id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		response.Error(c, errors.New("invalid user ID format"))
		return
	}

	daysStr := c.DefaultQuery("days", "30")
	limitStr := c.DefaultQuery("limit", "100")

	days, err := strconv.Atoi(daysStr)
	if err != nil || days <= 0 {
		days = 30
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > 1000 {
		limit = 100
	}

	events, err := h.eventService.GetUserHistory(ctx, userID, days, limit)
	if err != nil {
		h.logger.Error(ctx, "Failed to get user history",
			zap.String("userID", userID.String()),
			zap.Error(err),
		)
		response.Error(c, errors.New("failed to get user history"))
		return
	}

	eventResponses := h.convertEventsToResponses(events)
	historyResponse := &dto.UserHistoryResponse{
		UserID: userID,
		Events: eventResponses,
		Days:   days,
		Total:  len(eventResponses),
	}

	response.Success(c, historyResponse)
}

// @Summary Get session activity
// @Description Retrieve all events for a given session ID
// @Tags events
// @Produce json
// @Param sessionId path string true "Session ID (UUID)"
// @Success 200 {object} dto.SessionActivityResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /events/sessions/{sessionId}/activity [get]
func (h *Handler) GetSessionActivity(c *gin.Context) {
	ctx := c.Request.Context()

	sessionIDStr := c.Param("sessionId")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		response.Error(c, errors.New("invalid session ID format"))
		return
	}

	events, err := h.eventService.GetSessionActivity(ctx, sessionID)
	if err != nil {
		h.logger.Error(ctx, "Failed to get session activity",
			zap.String("sessionID", sessionID.String()),
			zap.Error(err),
		)
		response.Error(c, errors.New("failed to get session activity"))
		return
	}

	eventResponses := h.convertEventsToResponses(events)
	activityResponse := &dto.SessionActivityResponse{
		SessionID: sessionID,
		Events:    eventResponses,
		Total:     len(eventResponses),
	}

	response.Success(c, activityResponse)
}

func (h *Handler) handlerToServiceRequest(req *dto.CreateEventRequest) *dto.CreateEventRequest {
	return &dto.CreateEventRequest{
		EventID:   req.EventID,
		Type:      req.Type,
		UserID:    req.UserID,
		SessionID: req.SessionID,
		VideoID:   req.VideoID,
		Query:     req.Query,
		DwellTime: req.DwellTime,
		Timestamp: req.Timestamp,
	}
}

func (h *Handler) convertEventsToResponses(events []*entity.Event) []*dto.EventResponse {
	responses := make([]*dto.EventResponse, 0, len(events))

	for _, event := range events {
		eventResponse := &dto.EventResponse{
			EventID:   event.EventID.String(),
			Type:      event.Type,
			UserID:    event.UserID,
			SessionID: event.SessionID,
			VideoID:   event.VideoID,
			Query:     event.Query,
			DwellTime: event.DwellTime,
			CreatedAt: event.CreatedAt,
		}
		responses = append(responses, eventResponse)
	}

	return responses
}
