package domain

import (
	"time"

	"github.com/google/uuid"
)

type Question struct {
	Id          uuid.UUID
	Title       string
	Type        string
	Explanation string
	QuizId      uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   time.Time
}

type QuestionAggregate struct {
	Question
	Answers []Answer
}
