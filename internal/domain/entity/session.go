package entity

import (
	"time"

	"github.com/google/uuid"
)


type Session struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	UserID       *uuid.UUID `json:"user_id" db:"user_id"` 
	SessionToken string     `json:"session_token" db:"session_token"`

	
	StartedAt      time.Time  `json:"started_at" db:"started_at"`
	LastActivityAt time.Time  `json:"last_activity_at" db:"last_activity_at"`
	EndedAt        *time.Time `json:"ended_at" db:"ended_at"`
	IsActive       bool       `json:"is_active" db:"is_active"`

	
	EventCount      int `json:"event_count" db:"event_count"`           
	ViewCount       int `json:"view_count" db:"view_count"`             
	SearchCount     int `json:"search_count" db:"search_count"`         
	DurationSeconds int `json:"duration_seconds" db:"duration_seconds"` 

	
	PreferredCategories []int    `json:"preferred_categories" db:"preferred_categories"` 
	PreferredLanguages  []string `json:"preferred_languages" db:"preferred_languages"`   
}


func NewSession(sessionToken string) *Session {
	now := time.Now()
	return &Session{
		ID:                  uuid.New(),
		SessionToken:        sessionToken,
		StartedAt:           now,
		LastActivityAt:      now,
		IsActive:            true,
		EventCount:          0,
		ViewCount:           0,
		SearchCount:         0,
		DurationSeconds:     0,
		PreferredCategories: make([]int, 0),
		PreferredLanguages:  make([]string, 0),
	}
}


func (s *Session) SetUser(userID uuid.UUID) {
	s.UserID = &userID
}


func (s *Session) UpdateActivity() {
	s.LastActivityAt = time.Now()
	s.updateDuration()
}


func (s *Session) IncrementEventCount() {
	s.EventCount++
	s.UpdateActivity()
}


func (s *Session) IncrementViewCount() {
	s.ViewCount++
	s.UpdateActivity()
}


func (s *Session) IncrementSearchCount() {
	s.SearchCount++
	s.UpdateActivity()
}


func (s *Session) AddPreferredCategory(categoryID int) {
	
	for _, existing := range s.PreferredCategories {
		if existing == categoryID {
			return
		}
	}

	s.PreferredCategories = append(s.PreferredCategories, categoryID)

	
	if len(s.PreferredCategories) > 10 {
		s.PreferredCategories = s.PreferredCategories[len(s.PreferredCategories)-10:]
	}
}


func (s *Session) AddPreferredLanguage(language string) {
	
	for _, existing := range s.PreferredLanguages {
		if existing == language {
			return
		}
	}

	s.PreferredLanguages = append(s.PreferredLanguages, language)

	
	if len(s.PreferredLanguages) > 5 {
		s.PreferredLanguages = s.PreferredLanguages[len(s.PreferredLanguages)-5:]
	}
}


func (s *Session) End() {
	s.IsActive = false
	now := time.Now()
	s.EndedAt = &now
	s.LastActivityAt = now
	s.updateDuration()
}


func (s *Session) IsExpired(maxInactivity time.Duration) bool {
	return time.Since(s.LastActivityAt) > maxInactivity
}


func (s *Session) IsGuest() bool {
	return s.UserID == nil
}


func (s *Session) GetDuration() time.Duration {
	if s.EndedAt != nil {
		return s.EndedAt.Sub(s.StartedAt)
	}
	return s.LastActivityAt.Sub(s.StartedAt)
}


func (s *Session) updateDuration() {
	s.DurationSeconds = int(s.GetDuration().Seconds())
}


func (s *Session) GetEngagementLevel() string {
	if s.ViewCount >= 10 && s.SearchCount >= 3 {
		return "high"
	} else if s.ViewCount >= 5 || s.SearchCount >= 2 {
		return "medium"
	} else if s.ViewCount >= 1 || s.SearchCount >= 1 {
		return "low"
	}
	return "none"
}
