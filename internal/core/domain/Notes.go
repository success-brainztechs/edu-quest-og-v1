package domain

import (
	"github.com/google/uuid"
)

type UserLessonNotes struct {
	ID       uuid.UUID
	UserID   uuid.UUID
	LessonID uuid.UUID
	Notes    string
}
