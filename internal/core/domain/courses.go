package domain

import (
	"time"

	"github.com/google/uuid"
)

type Courses struct {
	ID                uuid.UUID
	CourseTitle       string
	Category          uuid.UUID
	CourseLevel       string
	CourseDescription string
	CoverImage        string
	CreatedBy         uuid.UUID
	Status            string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         time.Time
}

type CourseAggegate struct {
	Courses
	CourseCategory *CourseCategory
}
type CourseDetails struct {
	CourseAggegate
	Chapters []ChapterAggregate
}

type CourseDetail struct {
	Courses
	CategoryName string
	Chapter      []Chapters
	Lesson       []Lessons
	Video        []*Video
	Pdf          []*Pdf
}
