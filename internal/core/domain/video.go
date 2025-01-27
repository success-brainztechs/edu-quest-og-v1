package domain

import (
	"time"

	"github.com/google/uuid"
)

type Video struct {
	Id        uuid.UUID
	LessonID  uuid.UUID
	Title     string
	VideoUrl  string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
