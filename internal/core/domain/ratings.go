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

type CourseStatus struct {
	CourseID     uuid.UUID `json:"course_id"`
	AdminRemarks string    `json:"admin_remarks"`
	Status       string    `json:"status"`
}
