package domain

import (
	"time"

	"github.com/google/uuid"
)

type Question struct {
	Id          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Type        string    `json:"type"`
	Explanation string    `json:"explanation"`
	QuizId      uuid.UUID `json:"quiz_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   time.Time `json:"deleted_at"`
}

type QuestionAggregate struct {
	Question
	Answers []Answer `json:"answers"`
}

type QuestionAnswerIds struct {
	QuestionId uuid.UUID   `json:"question_id"`
	AnswerIds  []uuid.UUID `json:"answer_ids"`
}
