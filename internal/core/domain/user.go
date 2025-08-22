package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	UserName  string    `json:"user_name"`
	Password  string    `json:"password"`
	RoleId    uuid.UUID `json:"role_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt time.Time `json:"deleted_at"`
	Role      *Role     `json:"role"`
}
type OTP struct {
	ID                uuid.UUID  `json:"id"`
	Otp               string     `json:"otp_code"`
	Token             uuid.UUID  `json:"verification_token"`
	CustomerProfileID uuid.UUID  `json:"customer_id"`
	ExpiresAt         time.Time  `json:"expires_at"`
	UsedAt            *time.Time `json:"used_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DeletedAt         *time.Time `json:"deleted_at"`
}

type UserAggregate struct {
	User     User     `json:"user"`
	RoleType string   `json:"role_type"`
	Profile  *Profile `json:"profile"`
	Token    string   `json:"token"`
}
type InstructorList struct {
	Count          int       `json:"count"`
	UserID         uuid.UUID `json:"user_id"`
	InstructorName string    `json:"instructor_name"`
}

type InstructorBioAggregate struct {
	Id                uuid.UUID `json:"id,omitempty"`
	ProfilePhotoUrl   string    `json:"profile_photo_url,omitempty"`
	Bio               string    `json:"bio" binding:"required,min=3"`
	Country           string    `json:"country" binding:"required"`
	DateOfBirth       string    `json:"date_of_birth" binding:"required"`
	Languages         []string  `json:"languages"`
	Categories        []string  `json:"categories"`
	YearsOfExperience string    `json:"years_of_experience" binding:"required"`
	EmploymentStatus  string    `json:"employment_status" binding:"required"`
	LinkedUrl         string    `json:"linkedin_url,omitempty"`
	AudienceLevels    []string  `json:"audience_levels"`
	TeachingMethods   []string  `json:"teaching_methods"`
}

type Certificate struct {
	Id                 string `json:"id,omitempty"`
	Subject            string `json:"subject" binding:"required"`
	CertificateName    string `json:"certificate_name" binding:"required"`
	Description        string `json:"description" binding:"required"`
	IssuedBy           string `json:"issued_by" binding:"required"`
	FromYear           int    `json:"from_year" binding:"required"`
	ToYear             int    `json:"to_year,omitempty"`
	CertificateFileUrl string `json:"certificate_file_url" binding:"required"`
}

type Education struct {
	Id                   string `json:"id,omitempty"`
	University           string `json:"university" binding:"required"`
	Degree               string `json:"degree" binding:"required"`
	Specialization       string `json:"specialization" binding:"required"`
	FromYear             int    `json:"from_year" binding:"required"`
	ToYear               int    `json:"to_year,omitempty"`
	DegreeCertificateUrl string `json:"degree_certificate_url" binding:"required"`
}

type Pricing struct {
	Id                   string  `json:"id,omitempty"`
	HourlyBaseRate       float64 `json:"hourly_base_rate" binding:"required"`
	TrialClassRate       float64 `json:"trial_class_rate,omitempty"`
	MultiSessionDiscount float64 `json:"multi_session_discount,omitempty"`
}

type AvailableTime struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type AvailabilityPerDay struct {
	Type           string          `json:"type"`
	AvailableTime  []AvailableTime `json:"available_time"`
	AvailableSlots []string        `json:"available_slots"`
}

type InstructorAvailability struct {
	Id           string               `json:"id,omitempty"`
	Timezone     string               `json:"timezone"`
	Availability []AvailabilityPerDay `json:"availability"`
}
type InstructorStats struct {
	TotalEnrolled    int     `json:"total_enrolled"`
	PublishedCourses int     `json:"published_courses"`
	DraftCourses     int     `json:"draft_courses"`
	InstructorRating float64 `json:"instructor_rating"`
	Revenue          float64 `json:"revenue"`
}
