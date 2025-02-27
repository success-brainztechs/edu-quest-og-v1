package domain

import (
	"time"

	"github.com/google/uuid"
)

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
