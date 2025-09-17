package dto

import (
	"time"

	"github.com/burbble/clip-search/internal/domain/entity"
	"github.com/google/uuid"
)

type CreateEventRequest struct {
	EventID   string           `json:"event_id"`
	Type      entity.EventType `json:"type"`
	UserID    *uuid.UUID       `json:"user_id,omitempty"`
	SessionID uuid.UUID        `json:"session_id"`
	VideoID   *uuid.UUID       `json:"video_id,omitempty"`
	Query     *string          `json:"query,omitempty"`
	DwellTime *int             `json:"dwell_ms,omitempty"`
	Timestamp *time.Time       `json:"timestamp,omitempty"`
}

type CreateEventResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	EventID string `json:"event_id"`
	Skipped bool   `json:"skipped,omitempty"`
}

type EventResponse struct {
	EventID   string           `json:"event_id"`
	Type      entity.EventType `json:"type"`
	UserID    *uuid.UUID       `json:"user_id,omitempty"`
	SessionID uuid.UUID        `json:"session_id"`
	VideoID   *uuid.UUID       `json:"video_id,omitempty"`
	Query     *string          `json:"query,omitempty"`
	DwellTime *int             `json:"dwell_ms,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
}

type UserHistoryResponse struct {
	UserID uuid.UUID        `json:"user_id"`
	Events []*EventResponse `json:"events"`
	Days   int              `json:"days"`
	Total  int              `json:"total"`
}

type SessionActivityResponse struct {
	SessionID uuid.UUID        `json:"session_id"`
	Events    []*EventResponse `json:"events"`
	Total     int              `json:"total"`
}
