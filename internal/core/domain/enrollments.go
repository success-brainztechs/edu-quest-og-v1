package domain

import (
	"time"

	"github.com/google/uuid"
)

type Enrollments struct {
	ID            uuid.UUID `json:"id"`
	CourseID      uuid.UUID `json:"course_id"`
	CourseType    string    `json:"course_type"`
	TransactionId uuid.UUID `json:"transaction_id,omitempty"`
	PaymentStatus *string   `json:"payment_status,omitempty"`
	UserID        uuid.UUID `json:"user_id"`
	CoursePrice   float64   `json:"course_price"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	DeletedAt     time.Time `json:"deleted_at"`
}

type CourseCount struct {
	EnrolledCourse  int `json:"enrolled_at"`
	CompletedCourse int `json:"completed_course"`
	ActiveCourse    int `json:"active_course"`
}
type PaymentDetails struct {
	PaymentMethod string `json:"payment_method"`
	PaymentType   string `json:"payment_type"`
}
