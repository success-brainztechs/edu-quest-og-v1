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
	Price             float64
	RatingID          uuid.UUID
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         time.Time
}

type CourseListAggregate struct {
	Courses
	Count int
}

type CourseAggegate struct {
	Courses
	CourseCategory *CourseCategory
}

type CourseDetails struct {
	CourseAggegate
	Chapters []ChapterAggregate
}

type CourseDetailsForStudent struct {
	CourseAggegate
	Chapters              []ChapterAggregate
	User                  *User
	Profile               *Profile
	ChapterCount          int
	Last_viewed_lesson_id uuid.UUID
}

type CourseList struct {
	Courses
	Profile     string
	Rating      int
	Category    string
	Total_count int
}
type CourseListForEnrolledStudent struct {
	Courses
	Profile         string
	Rating          int
	Category        string
	Total_count     int
	ProgressPercent float32
}
