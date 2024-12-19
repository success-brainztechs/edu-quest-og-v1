package domain

import (
	"time"

	"github.com/google/uuid"
)

type Courses struct {
	ID                uuid.UUID
	CourseTitle       string
	CategoryId        uint
	CourseLevel       string
	CourseDescription string
	CoverImage        string
	CreatedBy         uint
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         time.Time
}
