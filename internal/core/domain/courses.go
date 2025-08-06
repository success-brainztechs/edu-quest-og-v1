package domain

import (
	"time"

	"github.com/google/uuid"
)

type Courses struct {
	ID                uuid.UUID `json:"id"`
	CourseTitle       string    `json:"course_title"`
	CourseDescription string    `json:"course_description"`
	Category          uuid.UUID `json:"category"`
	CourseLevel       string    `json:"course_level"`
	CoverImage        string    `json:"cover_image"`
	CreatedBy         uuid.UUID `json:"created_by"`
	Status            string    `json:"status"`
	Price             float64   `json:"price"`
	RatingID          uuid.UUID `json:"rating_id"`
	AboutTheCourse    []string  `json:"about_the_course"`
	Prerequisites     []string  `json:"prerequisites"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	DeletedAt         time.Time `json:"deleted_at"`
}

type CourseListAggregate struct {
	Courses
	Count int `json:"count"`
}

type CourseAggegate struct {
	Courses
	CourseCategory *CourseCategory `json:"course_category"`
}

type CourseDetails struct {
	CourseAggegate
	Chapters []ChapterAggregate `json:"chapters"`
}
type CourseDetailsForStudent struct {
	CourseAggegate
	Chapters              []ChapterAggregate `json:"chapters"`
	User                  *User              `json:"user"`
	Profile               *Profile           `json:"profile"`
	ChapterCount          int                `json:"chapter_count"`
	Last_viewed_lesson_id uuid.UUID          `json:"last_viewed_lesson_id"`
}

type CourseList struct {
	Courses
	Profile     string `json:"profile"`
	Rating      int    `json:"rating"`
	Category    string `json:"category"`
	Total_count int    `json:"total_count"`
}
type CourseListForEnrolledStudent struct {
	Courses
	Profile         string  `json:"profile"`
	Rating          int     `json:"rating"`
	Category        string  `json:"category"`
	Total_count     int     `json:"total_count"`
	ProgressPercent float32 `json:"progress_percent"`
}
type CourseWithInstructor struct {
	ID                uuid.UUID `json:"course_id"`
	CourseTitle       string    `json:"title"`
	CourseDescription string    `json:"description"`
	CourseLevel       string    `json:"level"`
	CoverImage        string    `json:"cover_image"`
	Category          uuid.UUID `json:"category_id"`
	Instructor        Profile   `json:"instructor"`
}
