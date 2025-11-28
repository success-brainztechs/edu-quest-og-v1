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
	PhoneNumber       string     `json:"phone_number"`
	Token             uuid.UUID  `json:"verification_token"`
	CustomerProfileID uuid.UUID  `json:"customer_id"`
	ExpiresAt         time.Time  `json:"expires_at"`
	UsedAt            *time.Time `json:"used_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DeletedAt         *time.Time `json:"deleted_at"`
}
type PhoneOtp struct {
	UserID      uuid.UUID `json:"user_id"`
	PhoneNumber string    `json:"phone_number"`
}

type UserAggregate struct {
	User     User     `json:"user"`
	RoleType string   `json:"role_type"`
	Profile  *Profile `json:"profile"`
	Token    string   `json:"token,omitempty"`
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
	DeletedCategories []string  `json:"deleted_categories"`
	DeletedLanguages  []string  `json:"deleted_languages"`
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

type InstructorAvailability struct {
	Id           uuid.UUID       `json:"id"`
	Timezone     string          `json:"timezone"`
	Day          string          `json:"type"`
	Availability []AvailableTime `json:"available_time"`
}
type InstructorStats struct {
	TotalEnrolled    int     `json:"total_enrolled"`
	PublishedCourses int     `json:"published_courses"`
	DraftCourses     int     `json:"draft_courses"`
	InstructorRating float64 `json:"instructor_rating"`
	Revenue          float64 `json:"revenue"`
}
type AvailabilityPerDay struct {
	Type           string          `json:"type"`
	AvailableTime  []AvailableTime `json:"available_time"`
	AvailableSlots []string        `json:"available_slots,omitempty"`
}

type InstructorAvaiabilityWithProfileID struct {
	InstructorAvailability
	TutorID uuid.UUID
}

type InstructorBasicInfo struct {
	Id            string    `json:"profile_id,omitempty"`
	ProfilePic    string    `json:"profile_pic,omitempty"`
	FirstName     string    `json:"firstname"`
	MiddleName    string    `json:"middlename,omitempty"`
	LastName      string    `json:"lastname"`
	Email         string    `json:"email"`
	PhoneNumber   string    `json:"phonenumber"`
	DateOfBirth   string    `json:"date_of_birth"`
	Address       string    `json:"address"`
	Country       string    `json:"country"`
	IsVerified    bool      `json:"is_verified"`
	EmailVerified bool      `json:"is_email_verified"`
	PhoneVerified bool      `json:"is_phone_verified"`
	Created_At    time.Time `json:"joined_at"`
}

type GeneralCategory struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type InstructorAboutSkills struct {
	Bio                    string            `json:"bio"`
	Languages              []GeneralCategory `json:"languages"`
	Categories             []GeneralCategory `json:"categories"`
	YearsOfExperience      string            `json:"years_of_experience"`
	EmploymentStatus       string            `json:"employment_status"`
	TeachingMethod         []string          `json:"teaching_method"`
	PreferredAudienceLevel []string          `json:"preferred_audience_level"`
	Linkedin               string            `json:"linkedin"`
	IntroductionVideoUrl   string            `json:"introduction_video_url"`
	Video                  IntroVideo        `json:"video"`
}

type IntroVideo struct {
	ID                   string  `json:"id"`
	IntroductionVideoURL string  `json:"introduction_video_url"`
	UploadID             string  `json:"upload_id"`
	AssetID              string  `json:"asset_id"`
	PlaybackID           string  `json:"playback_id"`
	Duration             float64 `json:"duration"`
}

type InstructorProfileAggregate struct {
	BasicInfo      InstructorBasicInfo       `json:"basic_info"`
	AboutAndSkills InstructorAboutSkills     `json:"about_and_skills"`
	Certifications []*Certificate            `json:"certifications"`
	Educations     []*Education              `json:"educations"`
	Availability   AvailabilityDataAggregate `json:"availability"`
	Pricing        Pricing                   `json:"pricing"`
}

type InstructorAboutUpdate struct {
	Bio                string   `json:"bio"`
	NewLanguages       []string `json:"new_languages"`
	DeletedLanguages   []string `json:"deleted_languages"`
	NewCategories      []string `json:"new_categories"`
	DeletedCategories  []string `json:"deleted_categories"`
	TeachingExperience string   `json:"teaching_experience"`
	EmploymentStatus   string   `json:"employment_status"`
	AudienceLevels     []string `json:"audience_levels"`
	TeachingMethods    []string `json:"teaching_methods"`
	Linkedin           string   `json:"linkedin"`
	VideoUrl           string   `json:"video_url"`
	UploadId           string   `json:"upload_id"`
}

type InstructorCertificationUpdate struct {
	Certifications        []Certificate `json:"certifications"`
	DeletedCertificateIds []string      `json:"deleted_certificate_ids"`
}

type InstructorEducationUpdate struct {
	Educations          []Education `json:"educations"`
	DeletedEducationIds []string    `json:"deleted_education_ids"`
}

type UserList struct {
	ID         uuid.UUID `json:"id"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	Email      string    `json:"email"`
	Role       string    `json:"role"`
	Status     string    `json:"status"`
	Joined     time.Time `json:"joined_at"`
	TotalCount int       `json:"count"`
}
type AdminInstructorList struct {
	ID               uuid.UUID `json:"id"`
	FirstName        string    `json:"first_name"`
	LastName         string    `json:"last_name"`
	Email            string    `json:"email"`
	CourseCategories []string  `json:"course_categoy"`
	Submitted        time.Time `json:"submitted"`
	IsVerifed        bool      `json:"is_verified"`
}

type InstructorStudentList struct {
	ID         uuid.UUID `json:"id"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	Email      string    `json:"email"`
	ProfilePic string    `json:"profile_pic"`
	Courses    []string  `json:"courses"`
}

type InstructorCourseListWithStudent struct {
	Title    string                    `json:"title"`
	Students []StudentListInsideCourse `json:"students"`
}

type StudentListInsideCourse struct {
	FirstName  string  `json:"first_name"`
	LastName   string  `json:"last_name"`
	ProfilePic string  `json:"profile_pic"`
	Progress   float64 `json:"progress"`
}

type Verification struct {
	PhoneNumberVerified bool `json:"phone_verified"`
	EmailVerified       bool `json:"email_verified"`
}

type CompleteInstructorProfileUpdate struct {
	BasicInfo      InstructorBasicInfo           `json:"basic_info"`
	Abouts         InstructorAboutUpdate         `json:"abouts"`
	Certifications InstructorCertificationUpdate `json:"certifications"`
	Educations     InstructorEducationUpdate     `json:"educations"`
}

type Counts struct {
	UnverifiedInstructorCount int `json:"unverified_instructor_count"`
	PendingReviewCoursesCount int `json:"pending_review_courses_count"`
}
