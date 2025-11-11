package domain

import (
	"time"

	"github.com/google/uuid"
)

type Chapters struct {
	ID          uuid.UUID `json:"id,omitempty"`
	CourseID    uuid.UUID `json:"course_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Order       int       `json:"order"`
	Status      string    `json:"status"`
	CreatedBy   uuid.UUID `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   time.Time `json:"deleted_at"`
	Lessons     []Lessons `json:"lessons,omitempty"`
}

type ChapterAggregate struct {
	Chapters
	Lessons []LessonAggregate `json:"lessons"`
}

type UpdateChaptersAggregate struct {
	Chapters
	Lessons []UpdateLessonAggregate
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
