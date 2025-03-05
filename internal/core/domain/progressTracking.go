package domain

import (
	"time"

	"github.com/google/uuid"
)

type User_Course_Progress struct {
	Id                   uuid.UUID
	UserId               uuid.UUID
	CourseID             uuid.UUID
	ProgressPercentage   float64
	IsCompleted          bool
	CompletedAt          time.Time
	LastAccessedAt       time.Time
	CreatedAt            time.Time
	UpdateAt             time.Time
	LastAccessedLessonID uuid.UUID
}

type User_Lesson_Progress struct {
	ID          uuid.UUID
	UserId      uuid.UUID
	LessonId    uuid.UUID
	CourseId    uuid.UUID
	IsCompleted bool
	CompletedAt time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
