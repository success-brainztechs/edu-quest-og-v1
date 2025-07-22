package domain

import (
	"time"

	"github.com/google/uuid"
)

type Answer struct {
	Id         uuid.UUID `json:"id"`
	Answer     string    `json:"answer"`
	IsCorrect  bool      `json:"is_correct"`
	QuestionId uuid.UUID `json:"question_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	DeletedAt  time.Time `json:"deleted_at"`
}
