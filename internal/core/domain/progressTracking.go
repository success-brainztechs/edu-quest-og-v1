package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserCourseProgress struct {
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

type UserLessonProgress struct {
	ID          uuid.UUID `json:"id"`
	UserId      uuid.UUID `json:"user_id"`
	LessonId    uuid.UUID `json:"lesson_id"`
	CourseId    uuid.UUID `json:"course_id"`
	IsCompleted bool      `json:"is_completed"`
	CompletedAt time.Time `json:"completed_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UserChapterProgress struct {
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

type CompletedLesson struct {
	LessonID       uuid.UUID `json:"lesson_id"`
	LessonDuration string    `json:"lesson_duration"`
}
type StudentStats struct {
	CourseCompleted   int     `json:"course_completed"`
	CertificateEarned int     `json:"certificate_earned"`
	LearningHours     float64 `json:"learning_hours"`
}

type InstructorProfileProgress struct {
	Id        uuid.UUID
	Feature   string
	Step      int
	ProfileId uuid.UUID
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
