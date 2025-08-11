package domain

import (
	"time"

	"github.com/google/uuid"
)

type Lessons struct {
	ID          uuid.UUID  `json:"id"`
	ChapterID   uuid.UUID  `json:"chapter_id"`
	LessonType  string     `json:"lesson_type"`
	Order       int        `json:"order"`
	IsCompleted bool       `json:"is_completed"`
	Notes       string     `json:"notes"`
	Preview     bool       `json:"preview"`
	Duration    string     `json:"lesson_duration"`
	VideoID     *uuid.UUID `json:"video_id"`
	PdfID       *uuid.UUID `json:"pdf_id"`
	QuizID      *uuid.UUID `json:"quiz_id"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   time.Time  `json:"deleted_at"`
}

type LessonAggregate struct {
	Lessons
	Video *Video         `json:"video"`
	Pdf   *Pdf           `json:"pdf"`
	Quiz  *QuizAggregate `json:"quiz"`
}

type LessonAggregates struct {
	Lessons
	Video  *Video          `json:"video"`
	Pdf    *Pdf            `json:"pdf"`
	Quizes []QuizAggregate `json:"quizes"`
}
