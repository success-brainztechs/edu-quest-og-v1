package domain

import (
	"time"

	"github.com/google/uuid"
)

type Chapters struct {
	ID          uuid.UUID
	CourseID    uuid.UUID
	Title       string
	Description string
	Order       int
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   time.Time
	Lessons     []Lessons
}

type ChapterAggregate struct {
	Chapters
	Lessons []LessonAggregate
}

func NewChapter(
	title string,
	descrption string,
	order int,
) *Chapters {
	return &Chapters{
		ID:          uuid.New(),
		Title:       title,
		Description: descrption,
		Order:       order,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}
