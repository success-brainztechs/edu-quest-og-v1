package domain

import (
	"time"

	"github.com/google/uuid"
)

type Lessons struct {
	ID          uuid.UUID
	ChapterID   uuid.UUID
	LessonType  string
	Order       int
	IsCompleted bool
	Notes       string
	Preview     bool
	VideoID     *uuid.UUID
	PdfID       *uuid.UUID
	QuizID      *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   time.Time
}

type LessonAggregate struct {
	Lessons
	Video *Video
	Pdf   *Pdf
	Quiz  *QuizAggregate
}

type LessonAggregates struct {
	Lessons
	Video  *Video
	Pdf    *Pdf
	Quizes []QuizAggregate
}
