package dto

import (
	"time"

	"github.com/google/uuid"
)

type GetOverviewStatsRequest struct {
	From *time.Time `form:"from" binding:"omitempty" time_format:"2006-01-02T15:04:05Z07:00" json:"from"`
	To   *time.Time `form:"to" binding:"omitempty" time_format:"2006-01-02T15:04:05Z07:00" json:"to"`
}

type OverviewStatsResponse struct {
	Overall     *OverallStatsDetailResponse `json:"overall"`
	TopVideos   []*VideoRankingResponse     `json:"top_videos"`
	TopSearches []*SearchRankingResponse    `json:"top_searches"`
	TotalVideos int64                       `json:"total_videos"`
	TotalUsers  int64                       `json:"total_users"`
}

type OverallStatsDetailResponse struct {
	TotalViews     int64   `json:"total_views"`
	TotalUsers     int64   `json:"total_users"`
	TotalVideos    int64   `json:"total_videos"`
	AvgWatchTimeMs float64 `json:"avg_watch_time_ms"`
	TopEventType   string  `json:"top_event_type"`
	EventsCount    int64   `json:"events_count"`
}

type VideoRankingResponse struct {
	VideoID    uuid.UUID `json:"video_id"`
	ViewCount  int64     `json:"view_count"`
	LikeCount  int64     `json:"like_count"`
	ShareCount int64     `json:"share_count"`
	Rank       int       `json:"rank"`
}

type SearchRankingResponse struct {
	Query       string `json:"query"`
	SearchCount int64  `json:"search_count"`
	Rank        int    `json:"rank"`
}

type VideoAnalyticsStats struct {
	VideoID           uuid.UUID `json:"video_id"`
	ViewCount         int64     `json:"view_count"`
	CompleteViewCount int64     `json:"complete_view_count"`
	LikeCount         int64     `json:"like_count"`
	DislikeCount      int64     `json:"dislike_count"`
	ShareCount        int64     `json:"share_count"`
	AvgWatchTimeMs    float64   `json:"avg_watch_time_ms"`
	TotalWatchTimeMs  int64     `json:"total_watch_time_ms"`
	UniqueViewers     int64     `json:"unique_viewers"`
	ClickThroughRate  float64   `json:"click_through_rate"`
}

type OverallAnalyticsStats struct {
	TotalViews     int64   `json:"total_views"`
	TotalUsers     int64   `json:"total_users"`
	TotalVideos    int64   `json:"total_videos"`
	AvgWatchTimeMs float64 `json:"avg_watch_time_ms"`
	TopEventType   string  `json:"top_event_type"`
	EventsCount    int64   `json:"events_count"`
}

type VideoAnalyticsRanking struct {
	VideoID    uuid.UUID `json:"video_id"`
	ViewCount  int64     `json:"view_count"`
	LikeCount  int64     `json:"like_count"`
	ShareCount int64     `json:"share_count"`
	Rank       int       `json:"rank"`
}

type SearchAnalyticsRanking struct {
	Query       string `json:"query"`
	SearchCount int64  `json:"search_count"`
	Rank        int    `json:"rank"`
}
