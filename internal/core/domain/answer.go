package domain

import (
	"time"

	"github.com/google/uuid"
)

type Answer struct {
	Id         uuid.UUID
	Answer     string
	IsCorrect  bool
	QuestionId uuid.UUID
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  time.Time
}
