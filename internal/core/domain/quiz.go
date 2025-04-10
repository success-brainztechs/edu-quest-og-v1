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

type StudentAnswers struct {
	Id         uuid.UUID
	StudentId  uuid.UUID
	QuizId     uuid.UUID
	QuestionId uuid.UUID
	AnswerId   uuid.UUID
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  time.Time
}

type QuizAggregate struct {
	Quiz
	Questions []QuestionAggregate
}
