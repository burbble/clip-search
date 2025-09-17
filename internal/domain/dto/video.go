package dto

import (
	"github.com/google/uuid"
)

type FeedType string

const (
	FeedTypePopular   FeedType = "popular"
	FeedTypeCommented FeedType = "commented"
	FeedTypeRandom    FeedType = "random"
)

type GetFeedRequest struct {
	Type   FeedType `form:"type" binding:"required,oneof=popular commented random"`
	Limit  int      `form:"limit" binding:"min=1,max=100"`
	Offset int      `form:"offset" binding:"min=0"`
}

type FeedResponse struct {
	Videos   []*VideoResponse `json:"videos"`
	Total    int64            `json:"total"`
	HasNext  bool             `json:"has_next"`
	FeedType string           `json:"feed_type"`
}

type VideoDetailResponse struct {
	ID           uuid.UUID           `json:"id"`
	Title        string              `json:"title"`
	Description  string              `json:"description"`
	VideoURL     string              `json:"video_url"`
	ThumbnailURL string              `json:"thumbnail_url"`
	Duration     int                 `json:"duration"`
	Tags         []string            `json:"tags"`
	Language     string              `json:"language"`
	Uploader     *UploaderResponse   `json:"uploader"`
	Category     *CategoryResponse   `json:"category"`
	Stats        *VideoStatsResponse `json:"stats"`
}
