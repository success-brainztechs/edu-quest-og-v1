package domain

import (
	"time"

	"github.com/google/uuid"
)

type User_Course_Progress struct {
	Id                   uuid.UUID  `json:"id"`
	UserId               uuid.UUID  `json:"user_id"`
	CourseID             uuid.UUID  `json:"course_id"`
	ProgressPercentage   float64    `json:"progress_percentage"`
	IsCompleted          bool       `json:"is_completed"`
	CompletedAt          time.Time  `json:"completed_at"`
	LastAccessedAt       time.Time  `json:"last_accessed_at"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdateAt             time.Time  `json:"updated_at"`
	LastAccessedLessonID *uuid.UUID `json:"last_accessed_lesson_id"`
}

type User_Lesson_Progress struct {
	ID          uuid.UUID `json:"id"`
	UserId      uuid.UUID `json:"user_id"`
	LessonId    uuid.UUID `json:"lesson_id"`
	CourseId    uuid.UUID `json:"course_id"`
	IsCompleted bool      `json:"is_completed"`
	CompletedAt time.Time `json:"completed_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type User_Chapter_Progress struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	ChapterID    uuid.UUID `json:"chapter_id"`
	CourseID     uuid.UUID `json:"course_id"`
	Is_Completed bool      `json:"is_completed"`
	CompletedAt  time.Time `json:"completed_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
type Event struct {
	UserID     uuid.UUID `json:"user_id"`
	CourseID   uuid.UUID `json:"course_id"`
	ChapterID  uuid.UUID `json:"chapter_id"`
	LessonID   uuid.UUID `json:"lesson_id"`
	ProfileIDs []Profile `json:"profile_ids"`
}
