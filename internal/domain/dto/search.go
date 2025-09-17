package dto

import (
	"time"

	"github.com/burbble/clip-search/internal/domain/entity"
	"github.com/google/uuid"
)

type SearchResults struct {
	Videos      []*entity.Video `json:"videos"`
	Total       int64           `json:"total"`
	Query       string          `json:"query"`
	Limit       int             `json:"limit"`
	Offset      int             `json:"offset"`
	HasNext     bool            `json:"has_next"`
	HasPrevious bool            `json:"has_previous"`
}

type SearchRequest struct {
	Query  string `form:"query" binding:"required,min=1,max=100" json:"q"`
	Limit  int    `form:"limit" binding:"omitempty,min=1,max=100" json:"limit"`
	Offset int    `form:"offset" binding:"omitempty,min=0" json:"offset"`
}

type SearchResponse struct {
	Videos      []VideoResponse `json:"videos"`
	Total       int64           `json:"total"`
	Query       string          `json:"query"`
	Limit       int             `json:"limit"`
	Offset      int             `json:"offset"`
	HasNext     bool            `json:"has_next"`
	HasPrevious bool            `json:"has_previous"`
}

type VideoResponse struct {
	ID           uuid.UUID  `json:"id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	ThumbnailURL string     `json:"thumbnail_url"`
	Duration     int        `json:"duration"`
	UploaderID   uuid.UUID  `json:"uploader_id"`
	CategoryID   *uuid.UUID `json:"category_id,omitempty"`
	ViewCount    int64      `json:"view_count"`
	LikeCount    int64      `json:"like_count"`
	CommentCount int64      `json:"comment_count"`
	Tags         []string   `json:"tags"`
	Language     string     `json:"language"`
	PublishedAt  time.Time  `json:"published_at"`
	CreatedAt    time.Time  `json:"created_at"`

	Stats    *VideoStatsResponse `json:"stats"`
	Uploader *UploaderResponse   `json:"uploader,omitempty"`
	Category *CategoryResponse   `json:"category,omitempty"`
}

type UploaderResponse struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	FullName string    `json:"full_name,omitempty"`
}

type CategoryResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type VideoStatsResponse struct {
	ViewCount        int64    `json:"view_count"`
	LikeCount        int64    `json:"like_count"`
	DislikeCount     int64    `json:"dislike_count"`
	CommentCount     int64    `json:"comment_count"`
	ShareCount       int64    `json:"share_count"`
	AvgWatchTime     *int     `json:"avg_watch_time,omitempty"`
	ClickThroughRate *float64 `json:"click_through_rate,omitempty"`
}
