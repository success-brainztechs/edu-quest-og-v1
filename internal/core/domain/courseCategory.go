package domain

import (
	"time"

	"github.com/google/uuid"
)

type CourseCategory struct {
	ID        uuid.UUID
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
