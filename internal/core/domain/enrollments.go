package domain

import (
	"time"

	"github.com/google/uuid"
)

type Enrollments struct {
	ID        uuid.UUID
	CourseID  uuid.UUID
	UserID    uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}

type CourseCount struct {
	EnrolledCourse  int
	CompletedCourse int
	ActiveCourse    int
}
