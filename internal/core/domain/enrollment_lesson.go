package domain

import (
	"time"

	"github.com/google/uuid"
)

type EnrollmentLesson struct {
	ID            uuid.UUID
	EnrollmentID  uuid.UUID
	CourseID      uuid.UUID
	LessonID      uuid.UUID
	UserID        uuid.UUID
	Has_Completed bool
	Notes         string
	IsViewed      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     time.Time
}
