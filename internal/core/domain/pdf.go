package domain

import (
	"time"

	"github.com/google/uuid"
)

type Pdf struct {
	Id        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	PdfUrl    string    `json:"pdf_url"`
	LessonID  uuid.UUID `json:"lesson_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt time.Time `json:"deleted_at"`
}
