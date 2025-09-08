package domain

import (
	"time"

	"github.com/google/uuid"
)

type Video struct {
	Id         uuid.UUID `json:"id"`
	LessonID   uuid.UUID `json:"lesson_id"`
	Title      string    `json:"title"`
	VideoUrl   string    `json:"video_url"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	DeletedAt  time.Time `json:"deleted_at"`
	UploadID   *string   `json:"upload_id,omitempty"`   // temporary, helps match webhook
	AssetID    *string   `json:"asset_id,omitempty"`    // permanent mux asset id
	PlaybackID *string   `json:"playback_id,omitempty"` // public playback id
	Duration   *float64  `json:"duration,omitempty"`    // seconds
}
