package domain

import (
	"time"

	"github.com/google/uuid"
)

type Lessons struct {
	ID          uuid.UUID  `json:"id"`
	ChapterID   uuid.UUID  `json:"chapter_id"`
	LessonType  string     `json:"lesson_type"`
	Order       int        `json:"order"`
	IsCompleted bool       `json:"is_completed"`
	Notes       string     `json:"notes"`
	Preview     bool       `json:"preview"`
	Duration    string     `json:"lesson_duration"`
	VideoID     *uuid.UUID `json:"video_id"`
	PdfID       *uuid.UUID `json:"pdf_id"`
	QuizID      *uuid.UUID `json:"quiz_id"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   time.Time  `json:"deleted_at"`
}

type LessonAggregate struct {
	Lessons
	Video *Video         `json:"video"`
	Pdf   *Pdf           `json:"pdf"`
	Quiz  *QuizAggregate `json:"quiz"`
}

type LessonAggregates struct {
	Lessons
	Video  *Video          `json:"video"`
	Pdf    *Pdf            `json:"pdf"`
	Quizes []QuizAggregate `json:"quizes"`
}

type UpdateAnswer struct {
	Id        uuid.UUID `json:"answer_id,omitempty"`
	Answer    string    `json:"answer"`
	IsCorrect bool      `json:"is_correct"`
}

type UpdateQuestionAggregate struct {
	Id               uuid.UUID      `json:"id,omitempty"`
	Title            string         `json:"title"`
	Type             string         `json:"type"`
	Answers          []UpdateAnswer `json:"answers"`
	DeletedAnswersId []uuid.UUID    `json:"deleted_answer_ids,omitempty"`
	Explanation      string         `json:"explanation"`
}

type UpdateQuizAggregate struct {
	Id               uuid.UUID                 `json:"id,omitempty"`
	Title            string                    `json:"title"`
	Description      string                    `json:"description"`
	TimeLimit        string                    `json:"time_limit"`
	PassingScore     float64                   `json:"passing_score"`
	Questions        []UpdateQuestionAggregate `json:"questions"`
	DeletedQuestions []uuid.UUID               `json:"deleted_questions,omitempty"`
}

type UpdateLessonAggregate struct {
	Id       uuid.UUID            `json:"id,omitempty"`
	CourseID uuid.UUID            `json:"course_id"`
	Type     string               `json:"type"`
	Preview  bool                 `json:"preview"`
	Duration string               `json:"lesson_duration"`
	Order    int                  `json:"order"`
	Video    *Video               `json:"video"`
	Pdf      *Pdf                 `json:"pdf"`
	Quiz     *UpdateQuizAggregate `json:"quiz"`
}
