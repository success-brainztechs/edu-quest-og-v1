package domain

import (
	"time"

	"github.com/google/uuid"
)

type Quiz struct {
	Id        uuid.UUID
	LessonID  uuid.UUID
	Title     string
	Quiz_url  string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
