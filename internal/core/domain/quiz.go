package domain

import (
	"time"

	"github.com/google/uuid"
)

type Quiz struct {
	Id           uuid.UUID `json:"id"`
	LessonID     uuid.UUID `json:"lesson_id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	TimeLimit    string    `json:"time_limit"`
	PassingScore float64   `json:"passing_score"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	DeletedAt    time.Time `json:"deleted_at"`
}

type StudentAnswers struct {
	Id         uuid.UUID `json:"id"`
	StudentId  uuid.UUID `json:"student_id"`
	QuizId     uuid.UUID `json:"quiz_id"`
	QuestionId uuid.UUID `json:"question_id"`
	AnswerId   uuid.UUID `json:"answer_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	DeletedAt  time.Time `json:"deleted_at"`
}

type QuizAggregate struct {
	Quiz
	Order     int                 `json:"order"`
	Questions []QuestionAggregate `json:"questions"`
}
