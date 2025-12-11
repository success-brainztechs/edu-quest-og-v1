package http

import (
	"errors"
	"math"
	"net/http"
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/util"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type userResponse struct {
	UserID     uuid.UUID `json:"user_id"`
	ProfileID  uuid.UUID `json:"profile_id"`
	FirstName  string    `json:"first_name"`
	MiddleName string    `json:"middle_name"`
	LastName   string    `json:"last_name"`
	Email      string    `json:"email"`
	CreatedAt  time.Time `json:"created_at"`
	Token      string    `json:"token"`
}

func newUserResponse(user *domain.UserAggregate) userResponse {
	return userResponse{
		UserID:     user.User.ID,
		ProfileID:  user.Profile.ID,
		FirstName:  user.Profile.FirstName,
		MiddleName: user.Profile.MiddleName,
		LastName:   user.Profile.LastName,
		Email:      user.User.UserName,
		CreatedAt:  user.User.CreatedAt,
		Token:      user.Token,
	}
}

type profileResponseForStudent struct {
	Id              uuid.UUID `json:"id"`
	FirstName       string    `json:"firstname"`
	MiddleName      string    `json:"middlename"`
	LastName        string    `json:"lastname"`
	Phone           string    `json:"phone"`
	Bio             string    `json:"bio"`
	Country         string    `json:"country"`
	ProfilePic      string    `json:"profile_pic"`
	Address         string    `json:"address"`
	Email           string    `json:"email"`
	Roletype        string    `json:"role_type"`
	UserID          uuid.UUID `json:"user_id"`
	IsEmailVerified bool      `json:"is_email_verified"`
	IsPhoneVerified bool      `json:"is_phone_verified"`
}

func getDetailsResponseForStudent(profile *domain.ProfileWithRole) profileResponseForStudent {
	return profileResponseForStudent{
		Id:              profile.ID,
		FirstName:       profile.FirstName,
		MiddleName:      profile.MiddleName,
		LastName:        profile.LastName,
		Phone:           profile.PhoneNumber,
		Country:         profile.Country,
		Bio:             profile.Bio,
		Address:         profile.Address,
		ProfilePic:      profile.ProfilePic,
		Email:           profile.Email,
		Roletype:        profile.RoleType,
		UserID:          profile.UserID,
		IsEmailVerified: profile.IsEmailVerified,
		IsPhoneVerified: profile.IsPhoneVerified,
	}
}

type profileResponse struct {
	Id                    uuid.UUID `json:"id"`
	FirstName             string    `json:"firstname"`
	MiddleName            string    `json:"middlename"`
	LastName              string    `json:"lastname"`
	Phone                 string    `json:"phone"`
	Bio                   string    `json:"bio"`
	Country               string    `json:"country"`
	ProfilePic            string    `json:"profile_pic"`
	Address               string    `json:"address"`
	Email                 string    `json:"email"`
	Roletype              string    `json:"role_type"`
	UserID                uuid.UUID `json:"user_id"`
	IsEmailVerified       bool      `json:"is_email_verified"`
	IsPhoneNumberVerified bool      `json:"is_phone_verified"`
}

func getDetailsResponseForInstructor(profile *domain.ProfileWithRole) profileResponse {
	return profileResponse{
		Id:                    profile.ID,
		FirstName:             profile.FirstName,
		MiddleName:            profile.MiddleName,
		LastName:              profile.LastName,
		Phone:                 profile.PhoneNumber,
		Country:               profile.Country,
		Bio:                   profile.Bio,
		Address:               profile.Address,
		ProfilePic:            profile.ProfilePic,
		Email:                 profile.Email,
		Roletype:              profile.RoleType,
		UserID:                profile.UserID,
		IsEmailVerified:       profile.IsEmailVerified,
		IsPhoneNumberVerified: profile.IsPhoneVerified,
	}
}

type NewChapter struct {
	ID uuid.UUID `json:"chapter_id"`
}

func newChapterResponse(chapter *domain.Chapters) NewChapter {
	return NewChapter{
		ID: chapter.ID,
	}
}

type NewCourse struct {
	ID         uuid.UUID `json:"course_id"`
	CoverImage string    `json:"cover_image"`
}

func newCourseResponse(course *domain.CourseAggegate) NewCourse {
	return NewCourse{
		ID:         course.ID,
		CoverImage: course.CoverImage,
	}
}

type UpdateCourse struct {
	ID         uuid.UUID `json:"course_id"`
	CoverImage string    `json:"cover_image"`
}

func newUpdateCourseResponse(course *domain.Courses) UpdateCourse {
	return UpdateCourse{
		ID:         course.ID,
		CoverImage: course.CoverImage,
	}
}

type CourseDetailsForInstructorDashboardResponse struct {
	ID                   uuid.UUID `json:"id"`
	Title                string    `json:"course_title"`
	Price                float64   `json:"price"`
	Description          string    `json:"course_description"`
	Level                string    `json:"course_level"`
	Status               string    `json:"course_status"`
	CoverImage           string    `json:"cover_image"`
	EnrolledStudentCount int       `json:"enrolled_student"`
	LessonCount          int       `json:"lesson_count"`
	Rating               float64   `json:"rating"`
	Category             string    `json:"category"`
	Duration             string    `json:"duration"`
	Revenue              float64   `json:"revenue"`
	ReviewCount          int16     `json:"review_count"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func newwCourseDetailsForInstructorDashboardResponse(course *domain.CourseList) CourseDetailsForInstructorDashboardResponse {
	return CourseDetailsForInstructorDashboardResponse{
		ID:                   course.ID,
		Description:          course.CourseDescription,
		Title:                course.CourseTitle,
		Price:                course.Price,
		Status:               course.Status,
		Level:                course.CourseLevel,
		CoverImage:           course.CoverImage,
		EnrolledStudentCount: course.EnrolledStudentCount,
		LessonCount:          course.LessonCount,
		Rating:               course.Rating,
		Category:             course.Category,
		Duration:             course.Duration,
		Revenue:              course.Revenue,
		ReviewCount:          course.ReviewCount,
		CreatedAt:            course.CreatedAt,
		UpdatedAt:            course.UpdatedAt,
	}
}

func newCourseListResponses(courses []*domain.CourseList) []CourseDetailsForInstructorDashboardResponse {
	res := make([]CourseDetailsForInstructorDashboardResponse, len(courses))
	for i, course := range courses {
		res[i] = newwCourseDetailsForInstructorDashboardResponse(course)
	}
	return res
}

type CourseSummaryResponse struct {
	CourseID        uuid.UUID `json:"course_id"`
	Title           string    `json:"title"`
	Firstname       string    `json:"first_name"`
	LastName        string    `json:"last_name"`
	CourseLevel     string    `json:"course_level"`
	Price           float64   `json:"price"`
	EnrolledStudent int       `json:"enrolled_student"`
	CourseDuration  string    `json:"course_duration"`
	Rating          float64   `json:"rating"`
	Image           string    `json:"image"`
	Category        string    `json:"category"`
}

func newCourseSummaryResponse(c *domain.CourseList) CourseSummaryResponse {
	return CourseSummaryResponse{
		CourseID:        c.ID,
		Firstname:       c.FirstName,
		LastName:        c.Lastname,
		CourseLevel:     c.CourseLevel,
		EnrolledStudent: c.EnrolledStudentCount,
		CourseDuration:  c.Duration,
		Title:           c.CourseTitle,
		Price:           c.Price,
		Rating:          c.Rating,
		Image:           c.CoverImage,
		Category:        c.Category,
	}
}

type ReviewAndStatsResponse struct {
	ReviewCount     int64                    `json:"review_count"`
	InstructorStats *InstructorStatsResponse `json:"instructor_stats"`
	Reviews         []*ReviewResponse        `json:"reviews"`
}

type InstructorStatsResponse struct {
	InstructorRating float64 `json:"instructor_rating"`
	CourseCount      int     `json:"course_count"`
	TotalEnrollment  int     `json:"total_enrollment"`
}

type ReviewResponse struct {
	ProfilePic string    `json:"profile_pic"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	Overall    float64   `json:"overall"`
	CreatedAt  time.Time `json:"created_at"`
	Comment    string    `json:"comment"`
}

func reviewAndStatsResponse(instructor *domain.Instructor, reviews []*domain.Review, count int64) ReviewAndStatsResponse {
	// Map instructor stats
	instructorStats := &InstructorStatsResponse{
		InstructorRating: instructor.InstructorRating,
		CourseCount:      instructor.TotalCourses,
		TotalEnrollment:  instructor.TotalEnrolledStudents,
	}

	// Map reviews
	reviewResponses := make([]*ReviewResponse, 0, len(reviews))
	for _, r := range reviews {
		reviewResponses = append(reviewResponses, &ReviewResponse{
			ProfilePic: r.ProfilePic,
			FirstName:  r.FirstName,
			LastName:   r.LastName,
			Overall:    r.Overall,
			CreatedAt:  r.CreatedAt,
			Comment:    r.Comment,
		})
	}

	return ReviewAndStatsResponse{
		ReviewCount:     count,
		InstructorStats: instructorStats,
		Reviews:         reviewResponses,
	}
}

type PaginatedData[T any] struct {
	Items      []T    `json:"items"`
	Page       uint64 `json:"page"`
	Size       uint64 `json:"size"`
	TotalCount int    `json:"total_count"`
}

func NewPaginatedData[T any](items []T, page, size uint64, totalCount int) PaginatedData[T] {
	return PaginatedData[T]{
		Items:      items,
		Page:       page,
		Size:       size,
		TotalCount: totalCount,
	}
}

type UpdateChapter struct {
	ID uuid.UUID `json:"chapter_id"`
}

func updateChapterResponse(chapter *domain.Chapters) UpdateChapter {
	return UpdateChapter{
		ID: chapter.ID,
	}
}

type NewBooking struct {
	ID uuid.UUID `json:"booking_id"`
}

func newSessionBookingResponse(booking *domain.Bookings) NewBooking {
	return NewBooking{
		ID: booking.ID,
	}

}

type NotificationResponse struct {
	ID       uuid.UUID `json:"id"`
	Title    string    `json:"title"`
	SubTitle string    `json:"sub_title"`
	Status   string    `json:"status"`
}

func newNotificationResponse(notifications []*domain.Notification) []NotificationResponse {
	var responses []NotificationResponse

	for _, n := range notifications {
		response := NotificationResponse{
			ID:       n.ID,
			Title:    n.Title,
			SubTitle: n.Subtitle,
			Status:   n.Status,
		}
		responses = append(responses, response)
	}

	return responses
}

type CourseCountResponse struct {
	EnrolledCourse  int `json:"enrolled_course"`
	ActiveCourse    int `json:"active_course"`
	CompletedCourse int `json:"completed_course"`
}

func courseCountResponse(count *domain.CourseCount) CourseCountResponse {
	return CourseCountResponse{
		EnrolledCourse:  count.EnrolledCourse,
		ActiveCourse:    count.ActiveCourse,
		CompletedCourse: count.CompletedCourse,
	}
}

func createQuestionResponseFromDomain(q *domain.QuestionAggregate) CreateQuestionResponse {
	var anses []AnswerResponse

	for _, a := range q.Answers {
		anses = append(anses, AnswerResponse{
			AnsId:     a.Id,
			Answer:    a.Answer,
			IsCorrect: a.IsCorrect,
		})
	}

	return CreateQuestionResponse{
		QuestionID: q.Id,
		Answers:    anses,
	}
}

type CreateQuizLessonResponse struct {
	LessonID uuid.UUID  `json:"lesson_id"`
	QuizID   *uuid.UUID `json:"quiz_id"`
}

func createQuizLessonResponse(lesson *domain.LessonAggregate) CreateQuizLessonResponse {
	return CreateQuizLessonResponse{
		LessonID: lesson.ID,
		QuizID:   lesson.QuizID,
	}
}

type CreateLessonResponse struct {
	LessonID uuid.UUID `json:"lesson_id"`
	Duration string    `json:"duration"`
}

func createLessonResponse(lesson *domain.LessonAggregate) CreateLessonResponse {
	return CreateLessonResponse{
		LessonID: lesson.ID,
		Duration: lesson.Duration,
	}
}

type UpdateLessonResponse struct {
	LessonID uuid.UUID `json:"lesson_id"`
	Message  string    `json:"message"`
}

func updateLessonResponse(lesson *domain.UpdateLessonAggregate) UpdateLessonResponse {
	return UpdateLessonResponse{
		LessonID: lesson.Id,
		Message:  "Update Successfully",
	}
}

type instructorProfileData struct {
	ProfileID           uuid.UUID         `json:"id"`
	InstructorRating    float64           `json:"rating"`
	SessionRating       float64           `json:"session_rating"`
	YearsOfExperience   string            `json:"experience"`
	InstructorVideoUrl  string            `json:"introduction_video_url"`
	Video               domain.IntroVideo `json:"video"`
	ProfilePic          string            `json:"profile_picture"`
	InstructorFirstName string            `json:"tutor_first_name"`
	InstructorLastName  string            `json:"tutor_last_name"`
	Bio                 string            `json:"bio"`
	Location            string            `json:"location"`
	Languages           []string          `json:"languages"`
	Categories          []string          `json:"course_categories"`

	HourlyBaseRate float64 `json:"hourly_rate"`
}

func InstructorProfileResponse(profile domain.InstructorProfile) instructorProfileData {
	// Convert availability from domain type to response type

	return instructorProfileData{
		ProfileID:           profile.ProfileID,
		InstructorRating:    profile.InstructorRating,
		SessionRating:       profile.SessionRating,
		YearsOfExperience:   profile.YearsOfExperience,
		InstructorVideoUrl:  profile.Video.IntroductionVideoURL,
		Video:               profile.Video,
		ProfilePic:          profile.ProfilePic,
		InstructorFirstName: profile.FirstName,
		InstructorLastName:  profile.LastName,
		Bio:                 profile.Bio,
		Location:            profile.Country,
		Languages:           profile.Languages,
		Categories:          profile.Categories,
		HourlyBaseRate:      profile.HourlyBaseRate,
	}
}

type InstructorProfileDetailsResponse struct {
	ID                uuid.UUID                         `json:"id"`
	Rating            *float64                          `json:"rating"`
	YearsOfExperience string                            `json:"experience"`
	IntroductionVideo *string                           `json:"introduction_video_url"`
	Video             domain.IntroVideo                 `json:"video"`
	ProfilePicture    *string                           `json:"profile_picture"`
	TutorFirstName    string                            `json:"tutor_first_name"`
	TutorLastName     string                            `json:"tutor_last_name"`
	Bio               *string                           `json:"bio"`
	Location          *string                           `json:"location"`
	Languages         []string                          `json:"languages"`
	CourseCategories  []string                          `json:"course_categories"`
	Availability      []InstructorAvailabilityResponse  `json:"availability"`
	Certifications    []InstructorCertificationResponse `json:"certifications"`
	Education         []InstructorEducationResponse     `json:"educations"`
	BookedDates       []BookedDatesResponse             `json:"booked_dates"`
	HourlyRate        *float64                          `json:"hourly_rate"`
}

type InstructorAvailabilityResponse struct {
	Day         string   `json:"type"`
	HourlySlots []string `json:"available_time"`
}

type InstructorCertificationResponse struct {
	Name     string `json:"name"`
	FromYear *int   `json:"from_year"`
	ToYear   *int   `json:"to_year"`
}

type InstructorEducationResponse struct {
	University string `json:"university"`
	Degree     string `json:"name"`
	FromYear   int    `json:"from_year"`
	ToYear     int    `json:"to_year,omitempty"`
}

type BookedDatesResponse struct {
	Date  string   `json:"date"`
	Slots []string `json:"slots"`
}

func instructorProfileDetailsResponse(p *domain.InstructorProfile) InstructorProfileDetailsResponse {

	availability := make([]InstructorAvailabilityResponse, 0, len(p.Availability))
	for _, a := range p.Availability {
		availability = append(availability, InstructorAvailabilityResponse{
			Day:         a.Day,
			HourlySlots: a.AvailableSlots,
		})
	}

	certifications := make([]InstructorCertificationResponse, 0, len(p.Certifications))
	for _, c := range p.Certifications {
		var fromYearPtr, toYearPtr *int
		if c.FromYear != 0 {
			fromYearPtr = &c.FromYear
		}
		if c.ToYear != 0 {
			toYearPtr = &c.ToYear
		}
		certifications = append(certifications, InstructorCertificationResponse{
			Name:     c.CertificateName,
			FromYear: fromYearPtr,
			ToYear:   toYearPtr,
		})
	}

	educations := make([]InstructorEducationResponse, 0, len(p.Education))
	for _, e := range p.Education {
		educations = append(educations, InstructorEducationResponse{
			University: e.University,
			Degree:     e.Degree,
			FromYear:   e.FromYear,
			ToYear:     e.ToYear,
		})
	}

	bookedDates := make([]BookedDatesResponse, 0, len(p.BookedDates))
	for _, b := range p.BookedDates {
		bookedDates = append(bookedDates, BookedDatesResponse{
			Date:  b.Date,
			Slots: b.Slots,
		})
	}

	return InstructorProfileDetailsResponse{
		ID:                p.ProfileID,
		Rating:            &p.InstructorRating,
		YearsOfExperience: p.YearsOfExperience,
		IntroductionVideo: &p.IntroductionVideo,
		Video:             p.Video,
		ProfilePicture:    &p.ProfilePic,
		TutorFirstName:    p.FirstName,
		TutorLastName:     p.LastName,
		Bio:               &p.Bio,
		Location:          &p.Country,
		Languages:         p.Languages,
		CourseCategories:  p.Categories,
		Availability:      availability,
		Certifications:    certifications,
		Education:         educations,
		HourlyRate:        &p.HourlyBaseRate,
		BookedDates:       bookedDates,
	}
}

type InstructorAvailabilityDetails struct {
	ID           uuid.UUID       `json:"id"`
	Timezone     string          `json:"timezone"`
	Day          string          `json:"type"`
	Availability []AvailableTime `json:"available_time"`
}

type CategoryResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func newCategoryResponse(c *domain.CourseCategory) *CategoryResponse {
	return &CategoryResponse{
		ID:   c.ID,
		Name: c.Name,
	}
}

func newCategoryListResponse(cats []*domain.CourseCategory) []*CategoryResponse {
	res := make([]*CategoryResponse, len(cats))
	for i, cat := range cats {
		res[i] = newCategoryResponse(cat)
	}
	return res
}

type CourseListResponse struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Category  string    `json:"category_name"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CourseDetailsForAdminResponse struct {
	Profile      *ProfileResponseForAdmin  `json:"profile"`
	Course       *CourseAggregateResponse  `json:"course"`
	Chapters     []ChapterResponseForAdmin `json:"chapters"`
	Status       string                    `json:"status"`
	Count        int                       `json:"count"`
	ChapterCount int                       `json:"chapter_count"`
	LessonCount  int                       `json:"lesson_count"`
}

type ProfileResponseForAdmin struct {
	FirstName  string    `json:"first_name"`
	MiddleName string    `json:"middle_name,omitempty"`
	LastName   string    `json:"last_name"`
	UserID     uuid.UUID `json:"user_id"`
}
type CourseCategoryResponse struct {
	Name string `json:"name"`
}
type CourseAggregateResponse struct {
	Course         *CourseResponseForAdmin `json:"courses"`
	CourseCategory *CourseCategoryResponse `json:"course_category"`
}

type CourseResponseForAdmin struct {
	CourseID            uuid.UUID `json:"id"`
	Title               string    `json:"course_title"`
	CourseDescription   string    `json:"course_description"`
	Category            string    `json:"course_category"`
	Level               string    `json:"course_level"`
	AboutTheCourse      []string  `json:"about_the_course"`
	CoursePrerequisites []string  `json:"prerequisites"`
	ImageURL            string    `json:"cover_image"`
	CourseDuration      string    `json:"duration"`
	Price               float64   `json:"price"`
	UpdateAt            time.Time `json:"updated_at"`
}

type ChapterResponseForAdmin struct {
	ChapterID   uuid.UUID                `json:"id"`
	Title       string                   `json:"title"`
	Description string                   `json:"description"`
	Order       int                      `json:"order"`
	Status      string                   `json:"status,omitempty"`
	Lessons     []LessonResponseForAdmin `json:"lessons"`
}

type LessonResponseForAdmin struct {
	LessonID       uuid.UUID              `json:"id"`
	Order          int                    `json:"order"`
	LessonDuration string                 `json:"lesson_duration"`
	Video          *VideoResponseForAdmin `json:"video,omitempty"`
	Pdf            *PdfResponseForAdmin   `json:"pdf,omitempty"`
	Quiz           *QuizResponseForAdmin  `json:"quiz,omitempty"`
}

type VideoResponseForAdmin struct {
	ID              uuid.UUID `json:"id"`
	Title           string    `json:"title"`
	ContentURL      string    `json:"video_url"`
	VideoPlaybackID string    `json:"playback_id"`
}

type PdfResponseForAdmin struct {
	ID         uuid.UUID `json:"id"`
	Title      string    `json:"title"`
	ContentURL string    `json:"pdf_url"`
}

type QuizResponseForAdmin struct {
	ID          uuid.UUID          `json:"id"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Questions   []QuestionResponse `json:"questions"`
}

type QuestionResponseForAdmin struct {
	ID      uuid.UUID        `json:"id"`
	Title   string           `json:"title"`
	Type    string           `json:"type"`
	Answers []AnswerResponse `json:"answers"`
}

type AnswerResponseForAdmin struct {
	ID     uuid.UUID `json:"id"`
	Answer string    `json:"answer"`
}

func CourseDetailsForAdminResp(course *domain.CourseDetailsForAdmin) *CourseDetailsForAdminResponse {
	// Convert profile
	profileResp := util.Convert[domain.Profile, ProfileResponseForAdmin](course.Profile)

	// Convert course
	courseResp := util.Convert[domain.Courses, CourseResponseForAdmin](&course.CourseAggegate.Courses)

	// Convert course category
	var categoryResp *CourseCategoryResponse
	if course.CourseAggegate.CourseCategory != nil {
		categoryResp = util.Convert[domain.CourseCategory, CourseCategoryResponse](course.CourseAggegate.CourseCategory)
	} else {
		categoryResp = &CourseCategoryResponse{Name: ""}
	}

	// Wrap into CourseAggregateResponse
	courseAggResp := &CourseAggregateResponse{
		Course:         courseResp,
		CourseCategory: categoryResp,
	}

	resp := &CourseDetailsForAdminResponse{
		Profile:      profileResp,
		Course:       courseAggResp,
		Status:       course.Status,
		Count:        len(course.Chapters),
		Chapters:     make([]ChapterResponseForAdmin, 0, len(course.Chapters)),
		ChapterCount: course.ChapterCount,
		LessonCount:  course.LessonCount,
	}

	for _, ch := range course.Chapters {
		chResp := util.Convert[domain.ChapterAggregate, ChapterResponseForAdmin](&ch)
		chResp.Lessons = make([]LessonResponseForAdmin, 0, len(ch.Lessons))

		for _, l := range ch.Lessons {
			lResp := util.Convert[domain.LessonAggregate, LessonResponseForAdmin](&l)
			chResp.Lessons = append(chResp.Lessons, *lResp)
		}
		resp.Chapters = append(resp.Chapters, *chResp)
	}

	return resp
}

type LanguageAndCategoryResponse struct {
	Languages  []*domain.Language  `json:"languages"`
	Categories []*CategoryResponse `json:"categories"`
}

func newLanguageAndCategoryResponse(langs []*domain.Language, cats []*domain.CourseCategory) LanguageAndCategoryResponse {
	return LanguageAndCategoryResponse{
		Languages:  langs,
		Categories: newCategoryListResponse(cats),
	}
}

type EnrollCourseResponse struct {
	CourseId         uuid.UUID `json:"course_id"`
	EnrollmentID     uuid.UUID `json:"enrollment_id"`
	CourseTrackingID uuid.UUID `json:"course_tracking_id"`
}

func enrollCourseResponse(enroll *domain.Enrollments, courseTracking *domain.UserCourseProgress) EnrollCourseResponse {
	return EnrollCourseResponse{
		CourseId:         enroll.CourseID,
		EnrollmentID:     enroll.ID,
		CourseTrackingID: courseTracking.Id,
	}
}

func validationError(ctx *gin.Context, err error) {
	errMsg := parseError(err)
	errRsp := newErrorResponse(errMsg)
	ctx.JSON(http.StatusBadRequest, errRsp)
}

// parseError parses error messages from the error object and returns a slice of error messages
func parseError(err error) []string {
	var errMsg []string

	if errors.As(err, &validator.ValidationErrors{}) {
		for _, err := range err.(validator.ValidationErrors) {
			errMsg = append(errMsg, err.Error())
		}
	} else {
		errMsg = append(errMsg, err.Error())
	}

	return errMsg
}

// errorResponse represents an error response body format
type errorResponse struct {
	Success  bool     `json:"success" example:"false"`
	Messages []string `json:"messages" example:"Error message 1, Error message 2"`
}

// newErrorResponse is a helper function to create an error response body
func newErrorResponse(errMsg []string) errorResponse {
	return errorResponse{
		Success:  false,
		Messages: errMsg,
	}
}

// handleAbort sends an error response and aborts the request with the specified status code and error message
func HandleAbort(ctx *gin.Context, err error) {
	statusCode, ok := errorStatusMap[err]
	if !ok {
		statusCode = http.StatusInternalServerError
	}

	errMsg := parseError(err)
	errRsp := newErrorResponse(errMsg)
	ctx.AbortWithStatusJSON(statusCode, errRsp)
}

var errorStatusMap = map[error]int{

	domain.ErrInternal:                    http.StatusInternalServerError,
	domain.ErrDataNotFound:                http.StatusNotFound,
	domain.ErrConflictingData:             http.StatusConflict,
	domain.ErrInvalidCredentials:          http.StatusUnauthorized,
	domain.ErrUnauthorized:                http.StatusUnauthorized,
	domain.ErrEmptyAuthorizationHeader:    http.StatusUnauthorized,
	domain.ErrInvalidAuthorizationHeader:  http.StatusUnauthorized,
	domain.ErrInvalidAuthorizationType:    http.StatusUnauthorized,
	domain.ErrInvalidToken:                http.StatusUnauthorized,
	domain.ErrExpiredToken:                http.StatusUnauthorized,
	domain.ErrForbidden:                   http.StatusForbidden,
	domain.ErrNoUpdatedData:               http.StatusBadRequest,
	domain.ErrInsufficientStock:           http.StatusBadRequest,
	domain.ErrInsufficientPayment:         http.StatusBadRequest,
	domain.ErrExisitingEmail:              http.StatusConflict,
	domain.ErrSameLesson:                  http.StatusBadRequest,
	domain.ErrStudentNotEnrolled:          http.StatusForbidden,
	domain.ErrinDurationFormat:            http.StatusBadRequest,
	domain.ErrWrongCurrentPassword:        http.StatusBadRequest,
	domain.ErrSamePassword:                http.StatusBadRequest,
	domain.ErrCannotMarkComplete:          http.StatusBadRequest,
	domain.ErrEmailPhoneNotVerified:       http.StatusBadRequest,
	domain.ErrEnrollement:                 http.StatusBadRequest,
	domain.ErrSessionBooking:              http.StatusBadRequest,
	domain.ErrHasPaymentRequest:           http.StatusConflict,
	domain.ErrCannotCancelWithdrawRequest: http.StatusBadRequest,
	domain.ErrBankDoesNotExist:            http.StatusNotFound,
}

func handleError(ctx *gin.Context, err error) {
	statusCode, ok := errorStatusMap[err]
	if !ok {
		statusCode = http.StatusInternalServerError
	}

	errMsg := parseError(err)
	errRsp := newErrorResponse(errMsg)
	ctx.JSON(statusCode, errRsp)
}

// response represents a response body format
type response struct {
	Success     bool   `json:"success" example:"true"`
	Message     string `json:"message" example:"Success"`
	Data        any    `json:"data,omitempty"`
	AccessToken any    `json:"access_token,omitempty"`
	Role        string `json:"role,omitempty"`
}

// newResponse is a helper function to create a response body
func newResponse(success bool, message string, data any) response {
	return response{
		Success: success,
		Message: message,
		Data:    data,
	}
}
func handleSuccess(ctx *gin.Context, data any) {
	rsp := newResponse(true, "Success", data)
	ctx.JSON(http.StatusOK, rsp)
}
func newLoginResponse(success bool, message string, accessToken any) response {
	return response{
		Success:     success,
		Message:     message,
		AccessToken: accessToken,
	}
}

// loginSuccess sends a success response with the specified access token
func loginSuccess(ctx *gin.Context, accessToken any) {
	rsp := newLoginResponse(true, "Successfully logged in", accessToken)
	ctx.JSON(http.StatusOK, rsp)
}

type UserListResponse struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	Status    string `json:"status"`
	Joined    string `json:"joined_at"`
}

type Pagination struct {
	Page       uint64 `json:"page"`
	Size       uint64 `json:"size"`
	TotalCount int    `json:"total_count,omitempty"`
	TotalPages int    `json:"total_pages,omitempty"`
}

type PaginatedUsersResponse struct {
	Message    string             `json:"message"`
	Success    bool               `json:"success"`
	Data       []UserListResponse `json:"data"`
	Pagination Pagination         `json:"pagination"`
}

func NewPaginatedUsersResponse(users []*domain.UserList, page uint64, total int, size uint64) PaginatedUsersResponse {
	var list []UserListResponse

	for _, u := range users {
		list = append(list, UserListResponse{
			ID:        u.ID.String(),
			FirstName: u.FirstName,
			LastName:  u.LastName,
			Email:     u.Email,
			Role:      u.Role,
			Status:    u.Status,
			Joined:    u.Joined.Format("2006-01-02"),
		})
	}

	pagination := Pagination{
		TotalCount: total,
		Page:       page,
		Size:       size,
		TotalPages: int(math.Ceil(float64(total) / float64(size))),
	}
	result := PaginatedUsersResponse{
		Success:    true,
		Message:    "Success",
		Data:       list,
		Pagination: pagination,
	}

	return result
}

type AdminInstructorListResponse struct {
	ID               string    `json:"id"`
	FirstName        string    `json:"first_name"`
	LastName         string    `json:"last_name"`
	Email            string    `json:"email"`
	CourseCategories []string  `json:"course_categories"`
	Submitted        time.Time `json:"submitted"`
	IsVerified       bool      `json:"is_verified"`
}

type PaginationForInstructorList struct {
	Page       uint64 `json:"page"`
	Size       uint64 `json:"size"`
	TotalCount int    `json:"total_count"`
	TotalPages int    `json:"total_pages"`
}

type PaginatedAdminInstructorListResponse struct {
	Message    string                        `json:"message"`
	Success    bool                          `json:"success"`
	Data       []AdminInstructorListResponse `json:"data"`
	Pagination PaginationForInstructorList   `json:"pagination"`
}

func NewPaginatedAdminInstructorListResponse(instructors []*domain.AdminInstructorList, page, size uint64, total int) PaginatedAdminInstructorListResponse {
	var list []AdminInstructorListResponse
	for _, i := range instructors {
		list = append(list, AdminInstructorListResponse{
			ID:         i.ID.String(),
			FirstName:  i.FirstName,
			LastName:   i.LastName,
			Email:      i.Email,
			Submitted:  i.Submitted,
			IsVerified: i.IsVerifed,
		})
	}

	return PaginatedAdminInstructorListResponse{
		Success: true,
		Message: "Success",
		Data:    list,
		Pagination: PaginationForInstructorList{
			Page:       page,
			Size:       size,
			TotalCount: total,
			TotalPages: int(math.Ceil(float64(total) / float64(size))),
		},
	}
}

type CourseListForAdminResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Category  string    `json:"category_name"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PaginatedCourseListForAdminResponse struct {
	Success    bool                         `json:"success"`
	Message    string                       `json:"message"`
	Data       []CourseListForAdminResponse `json:"data"`
	Pagination Pagination                   `json:"pagination"`
}

func NewPaginatedCourseListForAdminResponse(courses []*domain.CourseListForAdmin, page, size uint64, total int) PaginatedCourseListForAdminResponse {
	var list []CourseListForAdminResponse
	for _, c := range courses {
		list = append(list, CourseListForAdminResponse{
			ID:        c.ID.String(),
			Title:     c.Title,
			Status:    c.Status,
			FirstName: c.FirstName,
			LastName:  c.LastName,
			Category:  c.Category,
			UpdatedAt: c.UpdatedAt,
		})
	}

	return PaginatedCourseListForAdminResponse{
		Success: true,
		Message: "Success",
		Data:    list,
		Pagination: Pagination{
			Page:       page,
			Size:       size,
			TotalCount: total,
			TotalPages: int(math.Ceil(float64(total) / float64(size))),
		},
	}
}

type WithdrawalRequestListResponse struct {
	ID                  uuid.UUID `json:"id"`
	GrossAmount         float64   `json:"gross_amount"`
	PlatformFee         float64   `json:"platform_fee"`
	TaxWithholding      float64   `json:"tax_withholding"`
	ProcessingFee       float64   `json:"processing_fee"`
	NetAmount           float64   `json:"net_amount"`
	Status              string    `json:"status"`
	RequestedAt         time.Time `json:"requested_at"`
	SettledAt           time.Time `json:"settled_at"`
	InstructorProfileID uuid.UUID `json:"instructor_profile_id"`
	FirstName           string    `json:"first_name"`
	LastName            string    `json:"last_name"`
	Email               string    `json:"email"`
}

func withdrawalRequestListResponse(withdrawal *domain.WithdrawalRequestDetails) WithdrawalRequestListResponse {
	return WithdrawalRequestListResponse{
		ID:                  withdrawal.ID,
		GrossAmount:         withdrawal.GrossAmount,
		PlatformFee:         withdrawal.PlatformFee,
		TaxWithholding:      withdrawal.TaxWithholding,
		ProcessingFee:       withdrawal.ProcessingFee,
		NetAmount:           withdrawal.NetAmount,
		Status:              withdrawal.Status,
		RequestedAt:         withdrawal.RequestedAt,
		SettledAt:           withdrawal.SettledAt,
		InstructorProfileID: withdrawal.InstructorProfileID,
		FirstName:           withdrawal.FirstName,
		LastName:            withdrawal.LastName,
		Email:               withdrawal.Email,
	}
}

type WithdrawalRequestDetailsResponse struct {
	ID                  uuid.UUID  `json:"id"`
	GrossAmount         float64    `json:"gross_amount"`
	PlatformFee         float64    `json:"platform_fee"`
	TaxWithholding      float64    `json:"tax_withholding"`
	ProcessingFee       float64    `json:"processing_fee"`
	NetAmount           float64    `json:"net_amount"`
	Status              string     `json:"status"`
	RequestedAt         time.Time  `json:"requested_at"`
	InstructorProfileID uuid.UUID  `json:"instructor_profile_id"`
	Notes               *string    `json:"notes,omitempty"`
	SettledAt           *time.Time `json:"settled_at,omitempty"`
	FirstName           string     `json:"first_name"`
	LastName            string     `json:"last_name"`
	Email               string     `json:"email"`
	AccountHolderName   string     `json:"account_holder_name"`
	BankName            string     `json:"bank_name"`
	AccountNumber       string     `json:"account_number"`
	AccountType         string     `json:"account_type"`
}

func withdrawalRequestDetailsResponse(w *domain.WithdrawalRequestDetails) WithdrawalRequestDetailsResponse {
	var notes *string
	if w.Notes != "" {
		notes = &w.Notes
	}

	var settledAt *time.Time
	if !w.SettledAt.IsZero() {
		settledAt = &w.SettledAt
	}

	return WithdrawalRequestDetailsResponse{
		ID:                  w.ID,
		GrossAmount:         w.GrossAmount,
		PlatformFee:         w.PlatformFee,
		TaxWithholding:      w.TaxWithholding,
		ProcessingFee:       w.ProcessingFee,
		NetAmount:           w.NetAmount,
		Status:              w.Status,
		RequestedAt:         w.RequestedAt,
		InstructorProfileID: w.InstructorProfileID,
		Notes:               notes,
		SettledAt:           settledAt,
		FirstName:           w.FirstName,
		LastName:            w.LastName,
		Email:               w.Email,
		AccountHolderName:   w.AccountHolderName,
		BankName:            w.BankName,
		AccountNumber:       w.AccountNumber,
		AccountType:         w.AccountType,
	}
}
func withdrawalRequestListResponses(withdrawals []*domain.WithdrawalRequestDetails) []WithdrawalRequestListResponse {
	responses := make([]WithdrawalRequestListResponse, 0, len(withdrawals))
	for _, w := range withdrawals {
		responses = append(responses, withdrawalRequestListResponse(w))
	}
	return responses
}

type InstructorWithdrawalRequestDetailsResponse struct {
	ID             uuid.UUID  `json:"id"`
	GrossAmount    float64    `json:"gross_amount"`
	PlatformFee    float64    `json:"platform_fee"`
	TaxWithholding float64    `json:"tax_withholding"`
	ProcessingFee  float64    `json:"processing_fee"`
	NetAmount      float64    `json:"net_amount"`
	Status         string     `json:"status"`
	RequestedAt    time.Time  `json:"requested_at"`
	SettledAt      *time.Time `json:"settled_at,omitempty"`

	InstructorProfileID uuid.UUID `json:"instructor_profile_id"`

	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`

	RefNumber string `json:"ref_number"`
}

func instructorWithdrawalRequestDetailsResponse(w *domain.WithdrawalRequestDetails) InstructorWithdrawalRequestDetailsResponse {
	var settledAt *time.Time
	if !w.SettledAt.IsZero() {
		settledAt = &w.SettledAt
	}

	return InstructorWithdrawalRequestDetailsResponse{
		ID:                  w.ID,
		GrossAmount:         w.GrossAmount,
		PlatformFee:         w.PlatformFee,
		TaxWithholding:      w.TaxWithholding,
		ProcessingFee:       w.ProcessingFee,
		NetAmount:           w.NetAmount,
		Status:              w.Status,
		RequestedAt:         w.RequestedAt,
		SettledAt:           settledAt,
		InstructorProfileID: w.InstructorProfileID,

		FirstName: w.FirstName,
		LastName:  w.LastName,
		Email:     w.Email,

		RefNumber: w.RefNumber,
	}
}

type ConstantResponse struct {
	PlatformFeeRate    float64 `json:"platform_fee"`
	TaxWithholdingRate float64 `json:"tax_withhodling_fee"`
	ProcessingFee      float64 `json:"processing_fee"`
}

func constantsResponse(cs *domain.ConstantResponse) *domain.ConstantResponse {
	return &domain.ConstantResponse{
		PlatformFeeRate:    cs.PlatformFeeRate,
		TaxWithholdingRate: cs.TaxWithholdingRate,
		ProcessingFee:      cs.TaxWithholdingRate,
	}
}

type SystemConstantMapResponse map[string]string

func systemConstantMapResponse(constants []*domain.SiteParams) SystemConstantMapResponse {
	res := make(SystemConstantMapResponse, len(constants))

	for _, c := range constants {
		res[c.ParameterName] = c.ParameterValue
	}

	return res
}

type InstructorRevenueResponse struct {
	AvailableRevenue float64 `json:"available_revenue"`
	TotalRevenue     float64 `json:"total_revenue"`
}

func NewInstructorRevenueResponse(data *domain.InstructorRevenue) InstructorRevenueResponse {
	return InstructorRevenueResponse{
		AvailableRevenue: data.AvailableRevenue,
		TotalRevenue:     data.TotalRevenue,
	}
}

type AdminDashboardResponse struct {
	TotalRevenue     float64 `json:"total_revenue"`
	TotalPlatformFee float64 `json:"platform_commission"`
	TotalInstructor  int64   `json:"total_instructors"`
}

func NewAdminDashboardResponse(data *domain.DashBoardRevenue) AdminDashboardResponse {
	return AdminDashboardResponse{
		TotalPlatformFee: data.TotalPlatformCommission,
		TotalRevenue:     data.TotalRevenue,
		TotalInstructor:  data.ActiveInstructor,
	}
}

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// Constructor-style mapper
func loginResponse(resp *domain.LoginResponse) LoginResponse {
	return LoginResponse{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
	}
}

type CourseStatsResponse struct {
	TotalEnrollments int `json:"total_enrollments"`
	NotStarted       int `json:"not_started"`
	InProgress       int `json:"in_progress"`
	Completed        int `json:"completed"`
	ActiveStudent    int `json:"active"`
}

func NewCourseStatsResponse(stats *domain.CourseStats) CourseStatsResponse {
	return CourseStatsResponse{
		TotalEnrollments: stats.TotalEnrollments,
		NotStarted:       stats.NotStartedCount,
		InProgress:       stats.InProgressCount,
		Completed:        stats.CompletedCount,
		ActiveStudent:    stats.ActiveStudentCount,
	}
}

type SessionStatsResponse struct {
	TotalSessionsScheduled int `json:"total_sessions_scheduled"`
	SessionsCompleted      int `json:"sessions_completed"`
	UpcomingSessions       int `json:"upcoming_sessions"`
	StudentsAttended       int `json:"students_attended"`
}

func NewSessionStatsResponse(stats *domain.SessionStats) SessionStatsResponse {
	return SessionStatsResponse{
		TotalSessionsScheduled: stats.TotalSessionsScheduled,
		SessionsCompleted:      stats.SessionsCompleted,
		UpcomingSessions:       stats.UpcomingSessions,
		StudentsAttended:       stats.StudentsAttended,
	}
}

type StudentDashboardStats struct {
	CourseStats  CourseProgressStatsResponse    `json:"course_stats"`
	SessionStats SessionStatsResponseForStudent `json:"session_stats"`
}
type CourseProgressStatsResponse struct {
	Completed  int64 `json:"completed"`
	YetToStart int64 `json:"yet_to_start"`
	InProgress int64 `json:"in_progress"`
	Enrolled   int64 `json:"enrolled"`
}

func courseProgressStatsResponse(stats *domain.CourseProgressStatsForStudent) CourseProgressStatsResponse {
	return CourseProgressStatsResponse{
		Completed:  stats.Completed,
		YetToStart: stats.YetToStart,
		InProgress: stats.InProgress,
		Enrolled:   stats.Enrolled,
	}
}

type SessionStatsResponseForStudent struct {
	SessionsBooked   int64 `json:"sessions_booked"`
	SessionsAttended int64 `json:"sessions_attended"`
	UpcomingSessions int64 `json:"upcoming_sessions"`
}

func sessionStatsResponse(stats *domain.SessionStatsForStudent) SessionStatsResponseForStudent {
	{
		return SessionStatsResponseForStudent{
			SessionsBooked:   stats.SessionsBooked,
			SessionsAttended: stats.SessionsAttended,
			UpcomingSessions: stats.UpcomingSessions,
		}
	}
}
func studentDashboardStatsResponse(
	courseStats *domain.CourseProgressStatsForStudent,
	sessionStats *domain.SessionStatsForStudent,
) StudentDashboardStats {

	return StudentDashboardStats{
		CourseStats:  courseProgressStatsResponse(courseStats),
		SessionStats: sessionStatsResponse(sessionStats),
	}
}

type InstructorBankDetailsResponse struct {
	ID                  uuid.UUID `json:"id"`
	InstructorProfileID uuid.UUID `json:"instructor_profile_id"`
	AccountHolderName   string    `json:"account_holder_name"`
	BankName            string    `json:"bank_name"`
	AccountNumber       string    `json:"account_number"`
	AccountType         string    `json:"account_type"`
}

func NewInstructorBankDetailsResponse(a *domain.BankRecord) InstructorBankDetailsResponse {
	return InstructorBankDetailsResponse{
		ID:                  a.Id,
		InstructorProfileID: a.InstructorProfileId,
		AccountHolderName:   a.AccountHolderName,
		BankName:            a.BankName,
		AccountNumber:       a.AccountNumber,
		AccountType:         a.AccountType,
	}
}

type HelpRequestList struct {
	ID          uuid.UUID `json:"id"`
	FullName    string    `json:"full_name"`
	Email       string    `json:"email"`
	PhoneNumber string    `json:"phone_number"`
	Department  string    `json:"department"`
	Subject     string    `json:"subject"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func NewHelpRequestList(item *domain.HelpSupportRequest) HelpRequestList {
	return HelpRequestList{
		ID:          item.ID,
		FullName:    item.FullName,
		Email:       item.Email,
		PhoneNumber: item.PhoneNumber,
		Department:  item.Department,
		Subject:     item.Subject,
		Status:      item.Status,
		CreatedAt:   item.CreatedAt,
	}
}

type HelpRequestDetails struct {
	ID          uuid.UUID `json:"id"`
	FullName    string    `json:"full_name"`
	Email       string    `json:"email"`
	PhoneNumber string    `json:"phone_number"`
	Department  string    `json:"department"`
	Subject     string    `json:"subject"`
	Message     string    `json:"message"`
	Status      string    `json:"status"`
	Note        string    `json:"note"`
	Reply       string    `json:"reply"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewHelpRequestDetails(item *domain.HelpSupportRequest) HelpRequestDetails {
	return HelpRequestDetails{
		ID:          item.ID,
		FullName:    item.FullName,
		Email:       item.Email,
		PhoneNumber: item.PhoneNumber,
		Department:  item.Department,
		Subject:     item.Subject,
		Message:     item.Message,
		Status:      item.Status,
		Reply:       item.Reply,
		Note:        item.Note,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}

type UpdatedHelpResponse struct {
	ID     uuid.UUID `json:"id"`
	Status string    `json:"status"`
}

func NewUpdatedHelpResponse(req domain.UpdateHelpAndSupport) UpdatedHelpResponse {
	return UpdatedHelpResponse{
		ID:     req.ID,
		Status: req.Status,
	}
}

type CheckoutSessionResponse struct {
	SessionId uuid.UUID `json:"session_id"`
}

func CreateCheckoutSessionResponse(checkoutSession *domain.CheckoutSession) CheckoutSessionResponse {
	return CheckoutSessionResponse{
		SessionId: checkoutSession.Id,
	}
}

type InitiatePaymentResponse struct {
	PaymentId uuid.UUID                            `json:"payment_id"`
	Amount    float64                              `json:"amount"`
	Status    string                               `json:"status"`
	Esewa     domain.EsewaPaymentInitiationRequest `json:"esewa"`
}

func CreateInitiatePaymentResponse(payment *domain.InitiatePaymentAggregate) InitiatePaymentResponse {
	return InitiatePaymentResponse{
		PaymentId: payment.ID,
		Amount:    payment.Amount,
		Status:    payment.Status,
		Esewa:     payment.Esewa,
	}
}
