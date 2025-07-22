package domain

import (
	"time"

	"github.com/google/uuid"
)

type EnrollmentLesson struct {
	ID            uuid.UUID `json:"id"`
	EnrollmentID  uuid.UUID `json:"enrollment_id"`
	CourseID      uuid.UUID `json:"course_id"`
	LessonID      uuid.UUID `json:"lesson_id"`
	UserID        uuid.UUID `json:"user_id"`
	Has_Completed bool      `json:"has_completed"`
	Notes         string    `json:"notes"`
	IsViewed      bool      `json:"is_viewed"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	DeletedAt     time.Time `json:"deleted_at"`
}
