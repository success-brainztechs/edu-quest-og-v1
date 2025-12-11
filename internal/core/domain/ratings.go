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
type AvgSessionInstructorRating struct {
	InstructorID        uuid.UUID `json:"instructor_id"`
	AvgInstructorRating float64   `json:"avg_instructor_rating"`
	AvgSessionRating    float64   `json:"avg_session_rating"`
}
type CourseRatings struct {
	ID                 uuid.UUID `json:"id"`
	UserID             uuid.UUID `json:"user_id"`
	CourseID           uuid.UUID `json:"course_id"`
	RatingToken        uuid.UUID `json:"rating_token,omitempty"`
	ContentQuality     float64   `json:"content_quality,omitempty"`
	CourseDifficulty   float64   `json:"course_difficulty,omitempty"`
	PracticalValue     float64   `json:"practical_value,omitempty"`
	CourseOrganization float64   `json:"course_organization,omitempty"`
	ValueForMoney      float64   `json:"value_for_money,omitempty"`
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
	TeachingQuality   float64   `json:"teaching_quality,omitempty"`
	Engagement        float64   `json:"engagement,omitempty"`
	Responsiveness    float64   `json:"responsiveness,omitempty"`
	Support           float64   `json:"support,omitempty"`
	Communication     float64   `json:"communication,omitempty"`
	Overall           float64   `json:"overall,omitempty"`
	InstructorComment string    `json:"instructor_comment,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type RatingAggregate struct {
	CourseRatings
	InstructorRating InstructorRating
}
type CourseInfo struct {
	CourseTitle         string `json:"course_title"`
	InstructorFirstName string `json:"instructor_first_name"`
	InstructorLastName  string `json:"instructor_last_name"`
}
type SessionRating struct {
	ID               uuid.UUID `json:"id"`
	UserID           uuid.UUID `json:"user_id"`
	SessionID        uuid.UUID `json:"session_id"`
	TutorID          uuid.UUID `json:"tutor_id"`
	RatingToken      uuid.UUID `json:"rating_token,omitempty"`
	SessionQuality   float64   `json:"session_quality,omitempty"`
	TutorPreparation float64   `json:"tutor_preparation,omitempty"`
	Communication    float64   `json:"communication,omitempty"`
	Helpfulness      float64   `json:"helpfulness,omitempty"`
	TimeManagement   float64   `json:"time_management,omitempty"`
	Overall          float64   `json:"overall,omitempty"`
	SessionComment   string    `json:"session_comment,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type SessionRatingAggregate struct {
	SessionRating    SessionRating
	InstructorRating InstructorRating
}

type SessionRatingDetails struct {
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	BookedDate  time.Time `json:"booked_date"`
	BookedTimes []string  `json:"booked_times"`
}
