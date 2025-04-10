package domain

import (
	"time"

	"github.com/google/uuid"
)

type Quiz struct {
	Id          uuid.UUID
	LessonID    uuid.UUID
	Title       string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   time.Time
}

type QuizAggregate struct {
	Quiz
	Questions []QuestionAggregate
}
