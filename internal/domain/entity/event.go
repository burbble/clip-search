package entity

import (
	"time"

	"github.com/google/uuid"
)


type Event struct {
	EventID   uuid.UUID  `json:"event_id" db:"event_id"` 
	Type      EventType  `json:"type" db:"type"`
	UserID    *uuid.UUID `json:"user_id" db:"user_id"`       
	SessionID uuid.UUID  `json:"session_id" db:"session_id"` 
	VideoID   *uuid.UUID `json:"video_id" db:"video_id"`     
	Query     *string    `json:"query" db:"query"`           
	DwellTime *int       `json:"dwell_time" db:"dwell_time"` 

	CreatedAt time.Time `json:"created_at" db:"created_at"`
	TS        time.Time `json:"ts" db:"ts"` 
}


type EventType string

const (
	EventTypeViewStart    EventType = "view_start"
	EventTypeViewComplete EventType = "view_complete"
	EventTypeViewProgress EventType = "view_progress" 
	EventTypeLike         EventType = "like"
	EventTypeDislike      EventType = "dislike"
	EventTypeShare        EventType = "share"
	EventTypeComment      EventType = "comment"
	EventTypeSearchQuery  EventType = "search_query"
	EventTypeClickResult  EventType = "click_result" 
	EventTypeSubscribe    EventType = "subscribe"
	EventTypeUnsubscribe  EventType = "unsubscribe"
	EventTypePlaylistAdd  EventType = "playlist_add"
)


func NewEvent(eventID uuid.UUID, eventType EventType, sessionID uuid.UUID) *Event {
	return &Event{
		EventID:   eventID,
		Type:      eventType,
		SessionID: sessionID,
		CreatedAt: time.Now(),
		TS:        time.Now(),
	}
}


func (e *Event) SetUser(userID uuid.UUID) {
	e.UserID = &userID
}


func (e *Event) SetVideo(videoID uuid.UUID) {
	e.VideoID = &videoID
}


func (e *Event) SetQuery(query string) {
	e.Query = &query
}


func (e *Event) SetDwellTime(ms int) {
	e.DwellTime = &ms
}


func (e *Event) IsVideoEvent() bool {
	return e.VideoID != nil
}


func (e *Event) IsSearchEvent() bool {
	return e.Type == EventTypeSearchQuery || e.Type == EventTypeClickResult
}


func (e *Event) IsEngagementEvent() bool {
	engagementEvents := []EventType{
		EventTypeLike,
		EventTypeDislike,
		EventTypeShare,
		EventTypeComment,
		EventTypeSubscribe,
		EventTypePlaylistAdd,
	}

	for _, eventType := range engagementEvents {
		if e.Type == eventType {
			return true
		}
	}

	return false
}


func (e *Event) IsViewEvent() bool {
	return e.Type == EventTypeViewStart ||
		e.Type == EventTypeViewComplete ||
		e.Type == EventTypeViewProgress
}


func (e *Event) GetDwellTimeSeconds() float64 {
	if e.DwellTime == nil {
		return 0
	}
	return float64(*e.DwellTime) / 1000.0
}
