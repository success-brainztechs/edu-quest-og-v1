package domain

import (
	"time"

	"github.com/google/uuid"
)

type CourseCreatedAndId struct {
	CourseID  uuid.UUID `json:"course_id"`
	CreatedBy uuid.UUID `json:"created_by"`
}
type Courses struct {
	ID                   uuid.UUID `json:"id"`
	CourseTitle          string    `json:"course_title"`
	CourseDescription    string    `json:"course_description"`
	Category             uuid.UUID `json:"category"`
	CourseLevel          string    `json:"course_level"`
	CoverImage           string    `json:"cover_image"`
	CreatedBy            uuid.UUID `json:"created_by"`
	Status               string    `json:"status"`
	Price                float64   `json:"price"`
	Pricing              string    `json:"pricing_type"`
	Rating               float64   `json:"rating"`
	Duration             string    `json:"duration"`
	EnrolledStudentCount int       `json:"enrolled_student"`
	AboutTheCourse       []string  `json:"about_the_course"`
	AdminRemarks         string    `json:"admin_remarks"`
	Prerequisites        []string  `json:"prerequisites"`
	LessonCount          int       `json:"total_lesson_count"`
	ChapterCount         int       `json:"total_chapter_count"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
	DeletedAt            time.Time `json:"deleted_at"`
}

type CourseListAggregate struct {
	Courses
	Count int `json:"count"`
}
type CourseCategoryResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt time.Time `json:"deleted_at"`
}

type CourseListForAdmin struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Category  string    `json:"category_name"`
	UpdatedAt time.Time `json:"updated_at"`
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
	LessonCount           int                `json:"lesson_count"`
	Last_viewed_lesson_id uuid.UUID          `json:"last_viewed_lesson_id"`
	ProgressPercent       float64            `json:"progress_percent"`
}
type CourseDetailsForAdmin struct {
	CourseAggegate
	Chapters     []ChapterAggregate `json:"chapters"`
	User         *User              `json:"user"`
	Profile      *Profile           `json:"profile"`
	ChapterCount int                `json:"chapter_count"`
	LessonCount  int                `json:"lesson_count"`
}

type CourseList struct {
	Courses
	FirstName            string  `json:"instructor_first_name"`
	Lastname             string  `json:"instructor_last_name"`
	EnrolledStudentCount int     `json:"enrolled_student"`
	LessonCount          int     `json:"lesson_cout"`
	Rating               float64 `json:"rating"`
	Category             string  `json:"category"`
	TotalCount           int     `json:"total_count"`
	Revenue              float64 `json:"revenue"`
	ReviewCount          int16   `json:"review_count"`
}
type PaginatedCoursesResponse struct {
	Courses     []*CourseList `json:"courses"`
	NextURL     string        `json:"next_url,omitempty"`
	PreviousURL string        `json:"previous_url,omitempty"`
	HasMore     bool          `json:"has_more"`
}
type CursorPagination struct {
	CreatedAt time.Time `json:"created_at"`
	ID        uuid.UUID `json:"id"`
}

type CourseListForEnrolledStudent struct {
	Courses
	Profile         string  `json:"instructor"`
	Category        string  `json:"category"`
	TotalCount      int     `json:"total_count"`
	TotalLesson     int     `json:"total_lesson"`
	CompletedLesson int     `json:"completed_lesson"`
	TimeLeft        string  `json:"time_left"`
	ProgressPercent float64 `json:"progress"`
	IsComplted      bool    `json:"is_completed"`
}
type CourseWithInstructor struct {
	ID                  uuid.UUID `json:"course_id"`
	CourseTitle         string    `json:"title"`
	CourseDescription   string    `json:"description"`
	CourseLevel         string    `json:"level"`
	CoverImage          string    `json:"cover_image"`
	Category            uuid.UUID `json:"category_id"`
	InstructorProfileID uuid.UUID `json:"instructor_profile_id"`
	Instructor          Profile   `json:"instructor"`
}
type Price struct {
	CourseID    uuid.UUID
	Price       float64   `json:"price"`
	PricingType string    `json:"pricing_type"`
	UserId      uuid.UUID `json:"user_id"`
}

type Language struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type Instructor struct {
	TotalCourses          int     `json:"total_courses"`
	TotalEnrolledStudents int     `json:"total_enrolled_students"`
	InstructorRating      float64 `json:"instructor_rating"`
}
type Review struct {
	ProfilePic string    `json:"profile_pic"`
	FirstName  string    `json:"firstname"`
	LastName   string    `json:"lastname"`
	CreatedAt  time.Time `json:"created_at"`
	Overall    float64   `json:"overall"`
	Comment    string    `json:"comment"`
}

type ReviewAndStats struct {
	ReviewCount int64       `json:"review_cunt"`
	Reviews     []*Review   `json:"reviews"`
	Instructor  *Instructor `json:"instructor"`
}

type UpdateCourseContentAggregate struct {
	CourseId           uuid.UUID
	Chapters           []UpdateChaptersAggregate
	DeletedChapterIds  []uuid.UUID
	DeletedLessonsIds  []uuid.UUID
	DeletedQuestionIds []uuid.UUID
}
type CourseStatus struct {
	CourseID     uuid.UUID `json:"course_id"`
	AdminRemarks string    `json:"admin_remarks"`
	Status       string    `json:"status"`
	CourseTitle  string    `json:"course_title"`
	CreatedBy    uuid.UUID `json:"created_by"`
}
type CourseStatusByInstructor struct {
	CourseID uuid.UUID `json:"course_id"`
	Status   string    `json:"status"`
}
type CourseStats struct {
	TotalEnrollments   int
	NotStartedCount    int
	InProgressCount    int
	CompletedCount     int
	ActiveStudentCount int
}
type CourseProgressStatsForStudent struct {
	Completed  int64
	YetToStart int64
	InProgress int64
	Enrolled   int64
}
