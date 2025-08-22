package domain

import (
	"time"

	"github.com/google/uuid"
)

type InstructorProfile struct {
	ProfileID           uuid.UUID
	InstructorRating    float64
	YearsOfExperience   string
	InstructorVideoUrl  string
	ProfilePic          string
	InstructorFirstName string
	InstructorLastName  string
	Bio                 string
	Location            string
	Languages           []string
	Categories          []string
	Availability        []AvailabilityPerDay
	HourlyBaseRate      float64
}
type InstructorProfileDetails struct {
	ProfileID          string               `json:"profile_id"`
	InstructorRating   *float64             `json:"rating"`
	YearsOfExperience  string               `json:"years_of_experience"`
	InstructorVideoUrl *string              `json:"introduction_video_url"`
	ProfilePicture     *string              `json:"profile_picture"`
	FirstName          string               `json:"first_name"`
	LastName           string               `json:"last_name"`
	Bio                *string              `json:"bio"`
	Location           *string              `json:"location"`
	Languages          []string             `json:"languages"`
	Categories         []string             `json:"course_categories"`
	AvailabilityData   []AvailabilityPerDay `json:"availability_data"`
	Certifications     []Certification      `json:"certifications"`
	Education          []Education          `json:"education"`
	HourlyBaseRate     *float64             `json:"hourly_base_rate"`
}

// Certification represents a certification record
type Certification struct {
	CertificateName string `json:"certificate_name"`
	FromYear        *int   `json:"from_year"`
	ToYear          *int   `json:"to_year"`
}
type Bookings struct {
	ID             uuid.UUID  `json:"id"`
	TutorID        uuid.UUID  `json:"tutor_id"`
	StudentID      uuid.UUID  `json:"student_id"`
	SessionType    string     `json:"session_type"`
	BookedDate     string     `json:"booked_date"`
	BookedTimes    []string   `json:"booked_times"`
	SpecialRequest string     `json:"special_request"`
	PhoneNumber    string     `json:"phone_number"`
	BookingStatus  string     `json:"status"`
	AdminRemarks   string     `json:"admin_remarks"`
	ApprovedBy     uuid.UUID  `json:"approved_by"`
	SessionPrice   float64    `json:"session_price"`
	UploadFile     string     `json:"uploaded_file"`
	UpdatedBy      uuid.UUID  `json:"updated_by"`
	MeetLink       string     `json:"meet_link"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`
}
type SessionList struct {
	BookingID           uuid.UUID `json:"booking_id"`
	InstructorFirstName string    `json:"instructor_first_name"`
	InstructorLastName  string    `json:"instructor_last_name"`
	SessionPrice        float64   `json:"session_price"`
	BookedDate          time.Time `json:"booked_date"`
	Categories          []string  `json:"categories"`
	StudentFirstName    string    `json:"student_first_name"`
	StudentLastName     string    `json:"student_last_name"`
	SpecialRequest      string    `json:"special_request"`
	BookedTimes         []string  `json:"booked_times"`
	Status              string    `json:"status"`
	CreatedAt           time.Time `json:"created_at"`
}
type TutorSessionBooking struct {
	BookingID      uuid.UUID `json:"booking_id"`
	SessionPrice   float64   `json:"session_price"`
	BookedDate     time.Time `json:"booked_date"`
	StudentFirst   string    `json:"student_first_name"`
	StudentLast    string    `json:"student_last_name"`
	Email          string    `json:"email"`
	BookedTimes    []string  `json:"booked_times"`
	Status         string    `json:"status"`
	SpecialRequest string    `json:"special_request"`
}
type TutorStats struct {
	NumberOfBookings int     `json:"no_of_bookings"`
	UpcomingBookings int     `json:"upcoming_bookings"`
	Revenue          float64 `json:"revenue"`
}
type BookingStats struct {
	TotalSession      int     `json:"total_sessions"`
	ConfirmedBookings int     `json:"confirmed_bookings"`
	Pendingbookings   int     `json:"pending_bookings"`
	CompletedSessions int     `json:"completed_sessions"`
	Revenue           float64 `json:"revenue"`
}
