// ratings.go
package domain

import (
	"time"

	"github.com/google/uuid"
)

type Rating struct {
	ID            uuid.UUID  `json:"id"`
	UserID        uuid.UUID  `json:"user_id"`
	CourseID      uuid.UUID  `json:"course_id"`
	RatingToken   uuid.UUID  `json:"rating_token"`
	Clarity       int        `json:"clarity"`
	TeachingStyle int        `json:"teaching_style"`
	Engagement    int        `json:"engagement,"`
	Usefulness    int        `json:"usefulness"`
	ValueForMoney int        `json:"value_for_money"`
	Overall       float64    `json:"overall"`
	Comment       *string    `json:"comment"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     *time.Time `json:"deleted_at,"`
}
type CourseRating struct {
	CourseID        uuid.UUID `json:"course_id"`
	AvgCourseRating float64   `json:"avg_course_rating"`
}
type AvgInstructorRating struct {
	InstructorID        uuid.UUID `json:"instructor_id"`
	AvgInstructorRating float64   `json:"avg_instructor_rating"`
}
type CourseRatings struct {
	ID                 uuid.UUID `json:"id"`
	UserID             uuid.UUID `json:"user_id"`
	CourseID           uuid.UUID `json:"course_id"`
	RatingToken        uuid.UUID `json:"rating_token,omitempty"`
	ContentQuality     int       `json:"content_quality,omitempty"`
	CourseDifficulty   int       `json:"course_difficulty,omitempty"`
	PracticalValue     int       `json:"practical_value,omitempty"`
	CourseOrganization int       `json:"course_organization,omitempty"`
	ValueForMoney      int       `json:"value_for_money,omitempty"`
	Overall            float64   `json:"overall,omitempty"`
	CourseComment      string    `json:"course_comment,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
type InstructorRating struct {
	ID                uuid.UUID `json:"id"`
	InstructorID      uuid.UUID `json:"instructor_id"`
	StudentID         uuid.UUID `json:"student_id"`
	RatingToken       uuid.UUID `json:"rating_token,omitempty"`
	TeachingQuality   int       `json:"teaching_quality,omitempty"`
	Engagement        int       `json:"engagement,omitempty"`
	Responsiveness    int       `json:"responsiveness,omitempty"`
	Support           int       `json:"support,omitempty"`
	Communication     int       `json:"communication,omitempty"`
	Overall           float64   `json:"overall,omitempty"`
	InstructorComment string    `json:"instructor_comment,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type RatingAggregate struct {
	CourseRatings
	InstructorRating InstructorRating
}
