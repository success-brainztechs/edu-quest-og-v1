package domain

import (
	"time"

	"github.com/google/uuid"
)

type Lessons struct {
	ID         uuid.UUID
	ChapterID  uuid.UUID
	LessonTYpe string
	VideoID    uuid.UUID
	PdfID      uuid.UUID
	QuizID     uuid.UUID
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  time.Time
}
