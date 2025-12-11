package domain

import (
	"time"

	"github.com/google/uuid"
)

type DayAvailability struct {
	Day            string          `json:"day"`
	AvailableData  []AvailableTime `json:"available_data"`
	AvailableSlots []string        `json:"available_slots"`
}
type AvailabilityDataAggregate struct {
	Timezone     string                  `json:"timezone"`
	Availability []DayAndAvailablityData `json:"availability"`
}

type DayAndAvailablityData struct {
	Day           string          `json:"type"`
	AvailableData []AvailableTime `json:"available_time"`
}

type Certification struct {
	CertificateName string `json:"certificate_name"`
	FromYear        int    `json:"from_year"`
	ToYear          int    `json:"to_year"`
}

type Edu struct {
	Degree     string `json:"degree"`
	University string `json:"university"`
	FromYear   int    `json:"from_year"`
	ToYear     int    `json:"to_year"`
}

type InstructorProfile struct {
	ID                uuid.UUID         `json:"id"`
	ProfileID         uuid.UUID         `json:"profile_id"`
	InstructorRating  float64           `json:"instructor_rating"`
	YearsOfExperience string            `json:"years_of_experience"`
	SessionRating     float64           `json:"session_rating"`
	IntroductionVideo string            `json:"introduction_video_url"`
	Video             IntroVideo        `json:"video"`
	ProfilePic        string            `json:"profile_pic"`
	CreatedAt         time.Time         `json:"created_at"`
	FirstName         string            `json:"firstname"`
	LastName          string            `json:"lastname"`
	Bio               string            `json:"bio"`
	Country           string            `json:"country"`
	HourlyBaseRate    float64           `json:"hourly_base_rate"`
	Languages         []string          `json:"languages"`
	Categories        []string          `json:"categories"`
	Availability      []DayAvailability `json:"availability"`
	Certifications    []Certification   `json:"certifications"`
	Education         []Edu             `json:"education"`
	BookedDates       []BookedDates     `json:"booked_dates"`
}

type BookedDates struct {
	Date  string   `json:"date"`
	Slots []string `json:"slots"`
}

type InstructorProfileDetails struct {
	ProfileID          string                   `json:"profile_id"`
	InstructorRating   *float64                 `json:"rating"`
	YearsOfExperience  string                   `json:"years_of_experience"`
	InstructorVideoUrl *string                  `json:"introduction_video_url"`
	ProfilePicture     *string                  `json:"profile_picture"`
	FirstName          string                   `json:"first_name"`
	LastName           string                   `json:"last_name"`
	Bio                *string                  `json:"bio"`
	Location           *string                  `json:"location"`
	Languages          []string                 `json:"languages"`
	Categories         []string                 `json:"course_categories"`
	AvailabilityData   []InstructorAvailability `json:"availability_data"`
	Certifications     []Certification          `json:"certifications"`
	Education          []Education              `json:"education"`
	HourlyBaseRate     *float64                 `json:"hourly_base_rate"`
}

// Certification represents a certification record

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
	StudentID           uuid.UUID `json:"student_id"`
	TutorID             uuid.UUID `json:"tutor_id"`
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
	MeetLink       string    `json:"meeting_link"`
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
type StudentSessionBooking struct {
	MeetLink          string    `json:"meeting_link"`
	BookingID         uuid.UUID `json:"booking_id"`
	SessionPrice      float64   `json:"session_price"`
	BookedDate        time.Time `json:"booked_date"`
	TeacherFirst      string    `json:"instructor_first_name"`
	TeacherLast       string    `json:"instructor_last_name"`
	TeacherProfilePic string    `json:"instructor_profile_picture"`
	BookedTimes       []string  `json:"booked_times"`
	Status            string    `json:"status"`
	SpecialRequest    string    `json:"special_request"`
	Categories        []string  `json:"categories"`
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
type AdminStats struct {
	TotalUsers    int `json:"total_users"`
	AdminStaff    int `json:"admin_users"`
	PlatformUsers int `json:"platform_users"`
	ActiveUsers   int `json:"active_users"`
}
type InstructorCursorPagination struct {
	CreatedAt time.Time `json:"created_at"`
	ID        uuid.UUID `json:"id"`
}

type PaginatedInstructorsResponse struct {
	Instructors []InstructorProfile `json:"instructors"`
	HasMore     bool                `json:"has_more"`
	PreviousURL string              `json:"previous_cursor,omitempty"`
	NextURL     string              `json:"next_cursor,omitempty"`
}
type SessionStats struct {
	TotalSessionsScheduled int `json:"total_sessions_scheduled"`
	SessionsCompleted      int `json:"sessions_completed"`
	UpcomingSessions       int `json:"upcoming_sessions"`
	StudentsAttended       int `json:"students_attended"`
}
type SessionStatsForStudent struct {
	SessionsBooked   int64
	SessionsAttended int64
	UpcomingSessions int64
}
