package domain

import (
	"time"

	"github.com/google/uuid"
)

type Chapters struct {
	ID         uuid.UUID
	CourseID   uuid.UUID
	Title      string
	Descrption string
	Order      int
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  time.Time
}

func NewChapter(
	title string,
	descrption string,
	order int,
) *Chapters {
	return &Chapters{
		ID:         uuid.New(),
		Title:      title,
		Descrption: descrption,
		Order:      order,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
