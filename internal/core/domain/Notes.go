package domain

import (
	"github.com/google/uuid"
)

type UserLessonNotes struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	LessonID uuid.UUID `json:"lesson_id"`
	Notes    string    `json:"notes"`
}
