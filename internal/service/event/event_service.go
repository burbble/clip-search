package event

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/burbble/clip-search/internal/domain/dto"
	"github.com/burbble/clip-search/internal/domain/entity"
	eventRepo "github.com/burbble/clip-search/internal/infrastructure/repository/event"
	"github.com/burbble/clip-search/pkg/logger"
)

type eventService struct {
	eventRepo eventRepo.Repository
	logger    logger.Interface
}

func NewEventService(
	eventRepo eventRepo.Repository,
	logger logger.Interface,
) Service {
	return &eventService{
		eventRepo: eventRepo,
		logger:    logger,
	}
}

func (s *eventService) CreateEvent(ctx context.Context, req *dto.CreateEventRequest) error {

	if err := s.validateEventRequest(req); err != nil {
		s.logger.Warn(ctx, "Invalid event request",
			zap.String("eventID", req.EventID),
			zap.String("type", string(req.Type)),
			zap.Error(err),
		)
		return fmt.Errorf("invalid event request: %w", err)
	}

	exists, err := s.eventRepo.Exists(ctx, uuid.MustParse(req.EventID))
	if err != nil {
		s.logger.Error(ctx, "Failed to check event existence",
			zap.String("eventID", req.EventID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to check event existence: %w", err)
	}

	if exists {
		s.logger.Debug(ctx, "Event already exists, skipping",
			zap.String("eventID", req.EventID),
		)
		return nil
	}

	event := s.requestToEntity(req)

	err = s.eventRepo.Create(ctx, event)
	if err != nil {
		s.logger.Error(ctx, "Failed to create event",
			zap.String("eventID", req.EventID),
			zap.String("type", string(req.Type)),
			zap.Error(err),
		)
		return fmt.Errorf("failed to create event: %w", err)
	}

	s.logger.Debug(ctx, "Event created successfully",
		zap.String("eventID", req.EventID),
		zap.String("type", string(req.Type)),
	)

	return nil
}

func (s *eventService) CreateEventBatch(ctx context.Context, requests []*dto.CreateEventRequest) (createdCount int, skippedCount int, err error) {
	if len(requests) == 0 {
		return 0, 0, nil
	}

	for i, req := range requests {
		if err := s.validateEventRequest(req); err != nil {
			s.logger.Warn(ctx, "Invalid event request in batch",
				zap.Int("index", i),
				zap.String("eventID", req.EventID),
				zap.Error(err),
			)
			return 0, 0, fmt.Errorf("invalid event request at index %d: %w", i, err)
		}
	}

	events := make([]*entity.Event, 0, len(requests))
	for _, req := range requests {
		event := s.requestToEntity(req)
		events = append(events, event)
	}

	createdCount, skippedCount, err = s.eventRepo.CreateBatch(ctx, events)
	if err != nil {
		s.logger.Error(ctx, "Failed to create event batch",
			zap.Int("count", len(requests)),
			zap.Error(err),
		)
		return 0, 0, fmt.Errorf("failed to create event batch: %w", err)
	}

	s.logger.Info(ctx, "Event batch created successfully",
		zap.Int("count", len(requests)),
		zap.Int("created", createdCount),
		zap.Int("skipped", skippedCount),
	)

	return createdCount, skippedCount, nil
}

func (s *eventService) GetUserHistory(ctx context.Context, userID uuid.UUID, days int, limit int) ([]*entity.Event, error) {
	if days <= 0 {
		days = 30
	}
	if limit <= 0 || limit > 1000 {
		limit = 100
	}

	events, err := s.eventRepo.GetUserHistory(ctx, userID, days, limit)
	if err != nil {
		s.logger.Error(ctx, "Failed to get user history",
			zap.String("userID", userID.String()),
			zap.Int("days", days),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get user history: %w", err)
	}

	return events, nil
}

func (s *eventService) GetSessionActivity(ctx context.Context, sessionID uuid.UUID) ([]*entity.Event, error) {
	events, err := s.eventRepo.GetSessionActivity(ctx, sessionID)
	if err != nil {
		s.logger.Error(ctx, "Failed to get session activity",
			zap.String("sessionID", sessionID.String()),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get session activity: %w", err)
	}

	return events, nil
}

func (s *eventService) GetVideoStats(ctx context.Context, videoID uuid.UUID, from, to time.Time) (*dto.VideoAnalyticsStats, error) {
	stats, err := s.eventRepo.GetVideoStats(ctx, videoID, from, to)
	if err != nil {
		s.logger.Error(ctx, "Failed to get video stats",
			zap.String("videoID", videoID.String()),
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get video stats: %w", err)
	}

	return stats, nil
}

func (s *eventService) GetOverallStats(ctx context.Context, from, to time.Time) (*dto.OverallAnalyticsStats, error) {
	stats, err := s.eventRepo.GetOverallStats(ctx, from, to)
	if err != nil {
		s.logger.Error(ctx, "Failed to get overall stats",
			zap.Error(err),
		)
		return nil, fmt.Errorf("failed to get overall stats: %w", err)
	}

	return stats, nil
}

func (s *eventService) validateEventRequest(req *dto.CreateEventRequest) error {
	if req.EventID == "" {
		return fmt.Errorf("event_id is required")
	}

	if req.Type == "" {
		return fmt.Errorf("event type is required")
	}

	validTypes := []entity.EventType{
		entity.EventTypeViewStart,
		entity.EventTypeViewComplete,
		entity.EventTypeViewProgress,
		entity.EventTypeLike,
		entity.EventTypeDislike,
		entity.EventTypeShare,
		entity.EventTypeComment,
		entity.EventTypeSearchQuery,
		entity.EventTypeClickResult,
		entity.EventTypeSubscribe,
		entity.EventTypeUnsubscribe,
		entity.EventTypePlaylistAdd,
	}

	valid := false
	for _, validType := range validTypes {
		if req.Type == validType {
			valid = true
			break
		}
	}

	if !valid {
		return fmt.Errorf("invalid event type: %s", req.Type)
	}

	if (req.Type == entity.EventTypeViewStart ||
		req.Type == entity.EventTypeViewComplete ||
		req.Type == entity.EventTypeViewProgress ||
		req.Type == entity.EventTypeLike ||
		req.Type == entity.EventTypeDislike ||
		req.Type == entity.EventTypeShare ||
		req.Type == entity.EventTypeComment) && req.VideoID == nil {
		return fmt.Errorf("video_id is required for video events")
	}

	if req.Type == entity.EventTypeSearchQuery && (req.Query == nil || *req.Query == "") {
		return fmt.Errorf("query is required for search events")
	}

	if req.DwellTime != nil && *req.DwellTime < 0 {
		return fmt.Errorf("dwell_time must be non-negative")
	}

	return nil
}

func (s *eventService) requestToEntity(req *dto.CreateEventRequest) *entity.Event {
	event := entity.NewEvent(uuid.MustParse(req.EventID), req.Type, req.SessionID)

	if req.UserID != nil {
		event.SetUser(*req.UserID)
	}

	if req.VideoID != nil {
		event.SetVideo(*req.VideoID)
	}

	if req.Query != nil {
		event.SetQuery(*req.Query)
	}

	if req.DwellTime != nil {
		event.SetDwellTime(*req.DwellTime)
	}

	if req.Timestamp != nil {
		event.CreatedAt = *req.Timestamp
	} else {
		event.CreatedAt = time.Now()
	}

	return event
}
