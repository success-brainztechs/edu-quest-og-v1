package domain

import (
	"time"

	"github.com/google/uuid"
)

type Pdf struct {
	Id        uuid.UUID
	Title     string
	PdfUrl    string
	LessonID  uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
