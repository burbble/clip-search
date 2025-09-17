package entity

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type Video struct {
	ID           uuid.UUID `json:"id" db:"id"`
	Title        string    `json:"title" db:"title"`
	Description  string    `json:"description" db:"description"`
	VideoURL     string    `json:"video_url" db:"video_url"`
	ThumbnailURL string    `json:"thumbnail_url" db:"thumbnail_url"`
	Duration     int       `json:"duration" db:"duration"`
	UploaderID   uuid.UUID `json:"uploader_id" db:"uploader_id"`
	CategoryID   int       `json:"category_id" db:"category_id"`

	ViewCount    int64 `json:"view_count" db:"view_count"`
	LikeCount    int64 `json:"like_count" db:"like_count"`
	DislikeCount int64 `json:"dislike_count" db:"dislike_count"`
	CommentCount int64 `json:"comment_count" db:"comment_count"`
	ShareCount   int64 `json:"share_count" db:"share_count"`

	AvgWatchTime     float64 `json:"avg_watch_time" db:"avg_watch_time"`
	ClickThroughRate float64 `json:"click_through_rate" db:"click_through_rate"`

	Tags     []string `json:"tags" db:"tags"`
	Language string   `json:"language" db:"language"`

	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	PublishedAt *time.Time `json:"published_at" db:"published_at"`
	DeletedAt   *time.Time `json:"deleted_at" db:"deleted_at"`

	Uploader *User     `json:"uploader,omitempty"`
	Category *Category `json:"category,omitempty"`
}

type VideoStatus string

const (
	VideoStatusDraft      VideoStatus = "draft"
	VideoStatusProcessing VideoStatus = "processing"
	VideoStatusReview     VideoStatus = "review"
	VideoStatusPublished  VideoStatus = "published"
	VideoStatusRejected   VideoStatus = "rejected"
	VideoStatusDeleted    VideoStatus = "deleted"
)

func NewVideo(title, description, videoURL, thumbnailURL string, duration int, uploaderID uuid.UUID, categoryID int) *Video {
	return &Video{
		ID:               uuid.New(),
		Title:            title,
		Description:      description,
		VideoURL:         videoURL,
		ThumbnailURL:     thumbnailURL,
		Duration:         duration,
		UploaderID:       uploaderID,
		CategoryID:       categoryID,
		ViewCount:        0,
		LikeCount:        0,
		DislikeCount:     0,
		CommentCount:     0,
		ShareCount:       0,
		AvgWatchTime:     0,
		ClickThroughRate: 0,
		Tags:             make([]string, 0),
		Language:         "en",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
}

func (v *Video) Publish() {
	now := time.Now()
	v.PublishedAt = &now
	v.UpdatedAt = now
}

func (v *Video) IncrementViewCount() {
	v.ViewCount++
	v.UpdatedAt = time.Now()
}

func (v *Video) SetTags(tags []string) {
	cleanTags := make([]string, 0, len(tags))
	for _, tag := range tags {
		cleanTag := strings.TrimSpace(strings.ToLower(tag))
		if cleanTag != "" {
			cleanTags = append(cleanTags, cleanTag)
		}
	}
	v.Tags = cleanTags
	v.UpdatedAt = time.Now()
}
