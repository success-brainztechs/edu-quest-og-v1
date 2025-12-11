package http

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/brainztechs/edu-quest/internal/core/util"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CourseHandler struct {
	svc port.CourseService
}

func NewCourseHandler(service port.CourseService) *CourseHandler {
	return &CourseHandler{
		svc: service,
	}
}

type NewCourseRequest struct {
	Title             string   `json:"title"  binding:"required,min=3" `
	CourseDescription string   `json:"course_description"`
	Category          string   `json:"category" binding:"required"`
	Level             string   `json:"level" binding:"required,oneof=Beginner Intermediate Advance"`
	ImageUrl          string   `json:"image_url" binding:"required"`
	AboutTheCourse    []string `json:"about_the_course"`
	AddPrerequisite   []string `json:"course_prerequisites"`
}

func (h *CourseHandler) CreateCourse(ctx *gin.Context) {

	var req NewCourseRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {

		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}

	}
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}

	Course := domain.Courses{
		CourseTitle:       req.Title,
		CourseDescription: req.CourseDescription,
		CourseLevel:       strings.ToLower(req.Level),
		CoverImage:        req.ImageUrl,
		AboutTheCourse:    req.AboutTheCourse,
		Prerequisites:     req.AddPrerequisite,
		CreatedBy:         userPayload.UserId,
	}

	courseCategory := domain.CourseCategory{
		Name: req.Category,
	}
	courseAggregate := domain.CourseAggegate{
		Courses:        Course,
		CourseCategory: &courseCategory,
	}

	meta := extractMeta(ctx)
	c, err := h.svc.RegisterCourse(ctx, &courseAggregate, &meta)
	if err != nil {
		handleError(ctx, err)
		return
	}
	res := newCourseResponse(c)

	handleSuccess(ctx, res)

}

func (h *CourseHandler) GetCourse(ctx *gin.Context) {

	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	course := &domain.Courses{
		CreatedBy: userPayload.UserId,
	}

	c, err := h.svc.GetCourse(ctx, course)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response := make([]gin.H, 0)
	for _, c := range c {
		response = append(response, gin.H{
			"course_id":      c.ID,
			"title":          c.CourseTitle,
			"status":         c.Status,
			"price":          c.Price,
			"enrolled_count": c.Count,
		})
	}

	handleSuccess(ctx, response)
}

type UpdateCourseRequest struct {
	Title           string   `json:"title"`
	Category        string   `json:"category"`
	Level           string   `json:"level"`
	Description     string   `json:"description"`
	ImageUrl        string   `json:"image_url"`
	AboutTheCourse  []string `json:"about_the_course"`
	AddPrerequisite []string `json:"course_prerequisites"`
}

func (h *CourseHandler) UpdateCourse(ctx *gin.Context) {

	var req UpdateCourseRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return

	}
	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		// Handle invalid UUID
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	Course := domain.Courses{
		ID:                parsedID,
		CourseTitle:       req.Title,
		CourseDescription: req.Description,
		AboutTheCourse:    req.AboutTheCourse,
		Prerequisites:     req.AddPrerequisite,
		CourseLevel:       strings.ToLower(req.Level),
		CoverImage:        req.ImageUrl,
		CreatedBy:         userPayload.UserId,
	}
	meta := extractMeta(ctx)
	meta.UserID = userPayload.UserId

	_, err = h.svc.UpdateCourse(ctx, &Course, req.Category, &meta)
	if err != nil {
		handleError(ctx, err)
	}

	handleSuccess(ctx, nil)

}

type CourseResponse struct {
	Course   CourseReponse     `json:"course"`
	Chapters []ChapterResponse `json:"chapters"`
	Status   string            `json:"status"`
}

// Define a response struct for chapters with only the required fields
type ChapterResponse struct {
	ID          uuid.UUID        `json:"chapter_id"`
	Title       string           `json:"title"`
	Description string           `json:"description"`
	Order       int              `json:"order"`
	Lesson      []LessonResponse `json:"lessons"`
}
type LessonResponse struct {
	ID         uuid.UUID      `json:"lesson_id"`
	Order      int            `json:"order"`
	LessonType string         `json:"type"`
	Preview    bool           `json:"preview"`
	Duration   string         `json:"lesson_duration"`
	Video      *VideoResponse `json:"video"`
	Pdf        *PdfResponse   `json:"pdf"`
	Quiz       *QuizResponse  `json:"quiz"`
}
type VideoResponsForStudent struct {
	VideoTitle string `json:"title"`
}
type PdfResponsForStudent struct {
	PdfTitle string `json:"title"`
}
type VideoResponse struct {
	Id         uuid.UUID `json:"id,omitempty"`
	VideoTitle string    `json:"title"`
	ContentUrl string    `json:"content_url"`
	AssetID    string    `json:"asset_id"`
	PlayBackID string    `json:"playback_id"`
	UploadId   string    `json:"video_upload_id"`
}
type PdfResponse struct {
	Id         uuid.UUID `json:"id,omitempty"`
	PdfTitle   string    `json:"title"`
	ContentUrl string    `json:"content_url"`
}
type QuizResponse struct {
	QuizId       uuid.UUID          `json:"quiz_id"`
	QuizTitle    string             `json:"title"`
	Description  string             `json:"description"`
	TimeLimit    string             `json:"time_limit"`
	PassingScore float64            `json:"passing_score"`
	Question     []QuestionResponse `json:"questions"`
}

type QuestionResponse struct {
	QuestionID          uuid.UUID        `json:"question_id"`
	QuestionTitle       string           `json:"title"`
	QuestionType        string           `json:"type"`
	QuestionExplanation string           `json:"explanation"`
	Answers             []answerResponse `json:"answers"`
}
type answerResponse struct {
	AnswerId  uuid.UUID `json:"answer_id"`
	Answer    string    `json:"answer"`
	IsCorrect bool      `json:"is_correct"`
}

func (h *CourseHandler) GetCourseDetails(ctx *gin.Context) {

	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	id := ctx.Param("id")
	parsedID, err := uuid.Parse(id)
	if err != nil {
		handleError(ctx, err)
		return
	}

	courseDetail, err := h.svc.GetDetailCourse(ctx, userPayload.UserId, parsedID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response := CourseResponse{
		Course: CourseReponse{
			ID:                  courseDetail.CourseAggegate.Courses.ID,
			CourseTitle:         courseDetail.CourseAggegate.Courses.CourseTitle,
			CourseDescription:   courseDetail.CourseAggegate.CourseDescription,
			CategoryName:        courseDetail.CourseAggegate.CourseCategory.Name,
			CourseLevel:         courseDetail.CourseAggegate.Courses.CourseLevel,
			Status:              courseDetail.CourseAggegate.Status,
			AboutTheCourse:      courseDetail.CourseAggegate.Courses.AboutTheCourse,
			CoursePrerequisites: courseDetail.CourseAggegate.Courses.Prerequisites,
			CoverImage:          courseDetail.CourseAggegate.Courses.CoverImage,
			Price:               courseDetail.CourseAggegate.Price,
			Pricing:             courseDetail.CourseAggegate.Pricing,
			CourseDuration:      courseDetail.Duration,
			TotalChapterCount:   courseDetail.ChapterCount,
			TotalLessonCount:    courseDetail.LessonCount,
			UpdatedAt:           courseDetail.UpdatedAt,
		},
		Status:   courseDetail.CourseAggegate.Courses.Status,
		Chapters: make([]ChapterResponse, 0, len(courseDetail.Chapters)),
	}

	for _, chapter := range courseDetail.Chapters {
		chapterResp := ChapterResponse{
			ID:          chapter.Chapters.ID,
			Title:       chapter.Chapters.Title,
			Description: chapter.Chapters.Description,
			Order:       chapter.Chapters.Order,
			Lesson:      make([]LessonResponse, 0, len(chapter.Lessons)),
		}

		for _, lesson := range chapter.Lessons {
			lessonResp := LessonResponse{
				ID:         lesson.Lessons.ID,
				LessonType: lesson.Lessons.LessonType,
				Order:      lesson.Lessons.Order,
				Duration:   lesson.Duration,
				Preview:    lesson.Lessons.Preview,
			}

			// Handle video content
			if lesson.Video != nil {
				lessonResp.Video = &VideoResponse{
					Id:         lesson.Video.Id,
					VideoTitle: lesson.Video.Title,
					ContentUrl: lesson.Video.VideoUrl,
					AssetID:    lesson.Video.AssetID,
					PlayBackID: lesson.Video.PlaybackID,
					UploadId:   lesson.Video.UploadID,
				}
			}

			// Handle PDF content
			if lesson.Pdf != nil {
				lessonResp.Pdf = &PdfResponse{
					Id:         lesson.Pdf.Id,
					PdfTitle:   lesson.Pdf.Title,
					ContentUrl: lesson.Pdf.PdfUrl,
				}
			}

			// Handle quiz content
			if lesson.Quiz != nil {
				quizResp := QuizResponse{
					QuizId:       lesson.Quiz.Id,
					QuizTitle:    lesson.Quiz.Title,
					Description:  lesson.Quiz.Description,
					PassingScore: lesson.Quiz.PassingScore,
					TimeLimit:    lesson.Quiz.TimeLimit,
					Question:     make([]QuestionResponse, 0, len(lesson.Quiz.Questions)),
				}

				for _, question := range lesson.Quiz.Questions {
					questionResp := QuestionResponse{
						QuestionID:          question.Id,
						QuestionTitle:       question.Title,
						QuestionType:        question.Type,
						QuestionExplanation: question.Explanation,
						Answers:             make([]answerResponse, 0, len(question.Answers)),
					}

					for _, answer := range question.Answers {
						questionResp.Answers = append(questionResp.Answers, answerResponse{
							AnswerId:  answer.Id,
							Answer:    answer.Answer,
							IsCorrect: answer.IsCorrect,
						})
					}

					quizResp.Question = append(quizResp.Question, questionResp)
				}

				lessonResp.Quiz = &quizResp
			}

			chapterResp.Lesson = append(chapterResp.Lesson, lessonResp)
		}

		response.Chapters = append(response.Chapters, chapterResp)
	}

	handleSuccess(ctx, response)
}

type UpdateCourseStatus struct {
	Status      string `json:"status"`
	Price       string `json:"price"`
	PricingType string `json:"pricing_type"`
	Duration    string `json:"duration"`
}

func (h *CourseHandler) UpdateCourseStatusDurationPrice(ctx *gin.Context) {

	var req UpdateCourseStatus

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return

	}

	validStatuses := map[string]bool{
		"pending_review": true,
		"draft":          true,
	}

	if _, ok := validStatuses[req.Status]; !ok {
		handleError(ctx, errors.New("status not accepted"))
		return
	}

	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	meta := extractMeta(ctx)
	meta.UserID = userPayload.UserId

	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	if req.Price != "" {

		parsePrice, err := strconv.ParseFloat(req.Price, 64)

		if err != nil {
			handleError(ctx, err)
			return
		}

		price := domain.Price{
			CourseID:    parsedID,
			Price:       parsePrice,
			PricingType: req.PricingType,
			UserId:      userPayload.UserId,
		}
		err = h.svc.UpdateCoursePrice(ctx, &price, &meta)
		if err != nil {
			handleError(ctx, err)
			return
		}

	}
	if req.Duration != "" {
		err = h.svc.UpdateCourseDuration(ctx, req.Duration, parsedID)
		if err != nil {
			handleError(ctx, err)
			return
		}

	}
	if req.Status != "" {

		cs := domain.CourseStatusByInstructor{
			Status:   req.Status,
			CourseID: parsedID,
		}
		err = h.svc.UpdateCourseStatusByInstructor(ctx, &cs, &meta)
		if err != nil {
			validationError(ctx, err)
			return
		}
	}
	handleSuccess(ctx, nil)
}

type UpdateCourseStatusByAdmin struct {
	Status       string `json:"status"`
	AdminRemarks string `json:"admin_remarks"`
}

func (h *CourseHandler) UpdateCourseStatusByAdmin(ctx *gin.Context) {

	var req UpdateCourseStatusByAdmin

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return

	}
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}
	meta := extractMeta(ctx)
	meta.UserID = userPayload.UserId

	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)

	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	data := domain.CourseStatus{
		AdminRemarks: req.AdminRemarks,
		Status:       req.Status,
		CourseID:     parsedID,
	}
	if req.Status != "" {

		err = h.svc.UpdateCourseStatusByAdmin(ctx, data, &meta)
		if err != nil {
			validationError(ctx, err)
			return
		}
	}

	handleSuccess(ctx, nil)
}

type UpdateCoursePricingAndPrice struct {
	Price       float64 `json:"price"`
	PricingType string  `json:"pricing_type"`
}

func (h *CourseHandler) UpdateCoursePricingAndPrice(ctx *gin.Context) {
	var req UpdateCoursePricingAndPrice

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	meta := extractMeta(ctx)
	meta.UserID = userPayload.UserId

	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)

	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	price := domain.Price{
		CourseID:    parsedID,
		Price:       req.Price,
		PricingType: req.PricingType,
	}

	err = h.svc.UpdateCoursePrice(ctx, &price, &meta)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

type UpdateCourseStatusRequest struct {
	Status string `json:"status"`
}

func (h *CourseHandler) UpdateCourseStatus(ctx *gin.Context) {
	var req UpdateCourseStatusRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	meta := extractMeta(ctx)
	meta.UserID = userPayload.UserId

	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)

	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	cs := domain.CourseStatusByInstructor{
		Status:   req.Status,
		CourseID: parsedID,
	}

	err = h.svc.UpdateCourseStatusByInstructor(ctx, &cs, &meta)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

func (h *CourseHandler) DeleteCourse(ctx *gin.Context) {

	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}
	meta := extractMeta(ctx)
	meta.UserID = userPayload.UserId

	cid := ctx.Param("id")

	parseId, err := uuid.Parse(cid)
	if err != nil {
		validationError(ctx, err)
		return
	}
	err = h.svc.DeleteCourse(ctx, parseId, &meta)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)

}

func (h *CourseHandler) GetSingleDetailOfCourse(ctx *gin.Context) {

	id := ctx.Param("course_id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	c, err := h.svc.GetOneCourse(ctx, parsedID)

	if err != nil {
		handleError(ctx, err)
		return
	}
	res := newCourseSummaryResponse(c)
	handleSuccess(ctx, res)

}
func (h *CourseHandler) GetAllCourseCursor(ctx *gin.Context) {

	category := ctx.Query("category_id")

	userID := ctx.Query("instructor_id")

	searchString := ctx.Query("search")

	cursor := ctx.Query("cursor")

	limitStr := ctx.Query("limit")

	limit, err := strconv.ParseUint(limitStr, 10, 64)
	if err != nil || limit == 0 {
		limit = 9
	}

	resp, err := h.svc.GetAllCourseCursor(ctx, category, userID, searchString, cursor, limit)
	if err != nil {
		handleError(ctx, err)
		return
	}

	var items []CourseSummaryResponse
	for _, c := range resp.Courses {
		items = append(items, CourseSummaryResponse{
			CourseID:        c.ID,
			CourseDuration:  c.Duration,
			Firstname:       c.FirstName,
			LastName:        c.Lastname,
			CourseLevel:     c.CourseLevel,
			EnrolledStudent: c.EnrolledStudentCount,
			Title:           c.CourseTitle,
			Price:           c.Price,
			Rating:          c.Rating,
			Image:           c.CoverImage,
			Category:        c.Category,
		})
	}

	response := gin.H{
		"courses":         items,
		"cursor_next":     resp.NextURL,
		"cursor_previous": resp.PreviousURL,
		"limit":           limit,
		"hasMore":         resp.HasMore,
	}

	handleSuccess(ctx, response)
}

func (h *CourseHandler) GetAllCourse(ctx *gin.Context) {

	category := ctx.Query("category_id")
	userID := ctx.Query("instructor_id")
	page_no := ctx.Query("page")
	searchstring := ctx.Query("search")

	parsedpage, _ := strconv.ParseUint(page_no, 0, 64)

	size := ctx.Query("size")
	parsedsize, _ := strconv.ParseUint(size, 0, 64)

	courses, total_count, err := h.svc.GetAllCourse(ctx, category, userID, parsedpage, parsedsize, searchstring)

	if err != nil {
		handleError(ctx, err)
		return
	}

	var items []CourseSummaryResponse
	for _, c := range courses {
		items = append(items, CourseSummaryResponse{
			CourseID:        c.ID,
			CourseDuration:  c.Duration,
			Firstname:       c.FirstName,
			LastName:        c.Lastname,
			CourseLevel:     c.CourseLevel,
			EnrolledStudent: c.EnrolledStudentCount,
			Title:           c.CourseTitle,
			Price:           c.Price,
			Rating:          c.Rating,
			Image:           c.CoverImage,
			Category:        c.Category,
		})
	}
	paged := NewPaginatedData(items, parsedsize, parsedsize, total_count)
	handleSuccess(ctx, paged)

}
func (h *CourseHandler) GetAllCoursebyInstrucorID(ctx *gin.Context) {

	page_no := ctx.Query("page")

	parsedpage, _ := strconv.ParseUint(page_no, 0, 64)

	size := ctx.Query("size")
	parsedsize, _ := strconv.ParseUint(size, 0, 64)

	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	courses, err := h.svc.GetAllCourseByInstructorID(ctx, userPayload.UserId, parsedpage, parsedsize)

	if err != nil {
		handleError(ctx, err)
		return
	}

	resp := newCourseListResponses(courses)
	handleSuccess(ctx, resp)

}

func (h *CourseHandler) GetAllCategory(ctx *gin.Context) {

	category_name, err := h.svc.GetCategoryName(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response := make([]gin.H, 0)
	for _, c := range category_name {
		response = append(response, gin.H{
			"categoryID": c.ID,
			"name":       c.Name,
			"count":      c.Count,
		})
	}
	handleSuccess(ctx, response)
}

func (h *CourseHandler) GetInstructorNames(ctx *gin.Context) {

	instructor, err := h.svc.GetInstructorNameOfPublishedCourse(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response := make([]gin.H, 0)
	for _, c := range instructor {
		response = append(response, gin.H{
			"instructor_name": c.InstructorName,
			"count":           c.Count,
			"userid":          c.UserID,
		})
	}

	handleSuccess(ctx, response)
}

type CourseDetailsForStudent struct {
	Profile      ProfileResponse             `json:"profile"`
	Course       CourseReponse               `json:"course"`
	Chapters     []ChapterResponseForStudent `json:"chapters"`
	Status       string                      `json:"status"`
	ChapterCount int                         `json:"chapter_count"`
	LessonCount  int                         `json:"lesson_count"`
}

type ProfileResponse struct {
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	UserID     uuid.UUID `json:"user_id"`
	ProfilePic string    `json:"profile_pic"`
	Bio        string    `json:"bio"`
}
type CourseReponse struct {
	ID                   uuid.UUID `json:"course_id"`
	CourseTitle          string    `json:"title"`
	CourseDescription    string    `json:"course_description"`
	CategoryName         string    `json:"category"`
	Status               string    `json:"status"`
	CourseLevel          string    `json:"level"`
	AboutTheCourse       []string  `json:"about_the_course"`
	CoursePrerequisites  []string  `json:"course_prerequisites"`
	CoverImage           string    `json:"image_url"`
	Rating               string    `json:"course_rating"`
	EnrolledStudentCount int       `json:"enrolled_student"`
	CourseDuration       string    `json:"course_duration"`
	Price                float64   `json:"price"`
	Pricing              string    `json:"pricing"`
	TotalChapterCount    int       `json:"total_chapter_count"`
	TotalLessonCount     int       `json:"total_lesson_count"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// Define a response struct for chapters with only the required fields
type ChapterResponseForStudent struct {
	ID          uuid.UUID                  `json:"chapter_id"`
	Title       string                     `json:"title"`
	Description string                     `json:"description"`
	Order       int                        `json:"order"`
	Lesson      []LessonResponseForStudent `json:"lessons"`
}
type LessonResponseForStudent struct {
	ID         uuid.UUID                         `json:"lesson_id"`
	Order      int                               `json:"order"`
	Duration   string                            `json:"lesson_duration"`
	LessonType string                            `json:"type"`
	Video      *VideoResponsForStudentForStudent `json:"video"`
	Pdf        *PdfResponsForStudentForStudent   `json:"pdf"`
	Quiz       *QuizResponseForStudent           `json:"quiz"`
}
type QuizResponseForStudent struct {
	QuizTitle string `json:"title"`
}
type VideoResponsForStudentForStudent struct {
	VideoTitle string `json:"title"`
	VideoURL   string `json:"content_url"`
	PlayBackID string `json:"playback_id"`
}
type PdfResponsForStudentForStudent struct {
	PdfTitle string `json:"title"`
}

func (h *CourseHandler) GetReviewAndInstructorStats(ctx *gin.Context) {
	id := ctx.Param("course_id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	result, err := h.svc.GetReviewAndInstructorStats(ctx, parsedID)
	if err != nil {
		handleError(ctx, err)
		return
	}
	resp := reviewAndStatsResponse(result.Instructor, result.Reviews, result.ReviewCount)
	handleSuccess(ctx, resp)
}

func (h *CourseHandler) GetCourseDetailsForStudent(ctx *gin.Context) {

	id := ctx.Param("course_id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	courseDetail, err := h.svc.GetCourseDetailsForStudent(ctx, parsedID)
	if err != nil {
		handleError(ctx, err)
		return
	}
	convertedFloat := strconv.FormatFloat(courseDetail.Rating, 'f', 2, 64)
	// Build response
	response := CourseDetailsForStudent{
		ChapterCount: courseDetail.ChapterCount,
		LessonCount:  courseDetail.LessonCount,

		Profile: ProfileResponse{
			FirstName:  courseDetail.Profile.FirstName,
			LastName:   courseDetail.Profile.LastName,
			UserID:     courseDetail.CreatedBy,
			Bio:        courseDetail.Profile.Bio,
			ProfilePic: courseDetail.Profile.ProfilePic,
		},
		Course: CourseReponse{
			ID:                   courseDetail.ID,
			CourseTitle:          courseDetail.CourseTitle,
			CourseDescription:    courseDetail.CourseDescription,
			CategoryName:         courseDetail.CourseCategory.Name,
			CourseLevel:          courseDetail.CourseLevel,
			AboutTheCourse:       courseDetail.AboutTheCourse,
			CoursePrerequisites:  courseDetail.Prerequisites,
			CoverImage:           courseDetail.CoverImage,
			Rating:               convertedFloat,
			EnrolledStudentCount: courseDetail.EnrolledStudentCount,
			CourseDuration:       courseDetail.Duration,
			Price:                courseDetail.Price,
			Pricing:              courseDetail.Pricing},

		Chapters: make([]ChapterResponseForStudent, 0),
		Status:   courseDetail.Status,
	}

	// Map chapters & lessons
	for _, chapter := range courseDetail.Chapters {
		chapterResp := ChapterResponseForStudent{
			ID:          chapter.ID,
			Title:       chapter.Title,
			Description: chapter.Description,
			Order:       chapter.Order,
			Lesson:      make([]LessonResponseForStudent, 0),
		}

		for _, lesson := range chapter.Lessons {

			lessonResp := LessonResponseForStudent{
				ID:         lesson.ID,
				LessonType: lesson.LessonType,
				Order:      lesson.Order,
				Duration:   lesson.Duration,
			}

			switch lesson.LessonType {
			case "video":
				if lesson.Video != nil {
					lessonResp.Video = &VideoResponsForStudentForStudent{
						VideoTitle: lesson.Video.Title,
						VideoURL:   lesson.Video.VideoUrl,
						PlayBackID: lesson.Video.PlaybackID,
					}
				}
			case "pdf":
				if lesson.Pdf != nil {
					lessonResp.Pdf = &PdfResponsForStudentForStudent{
						PdfTitle: lesson.Pdf.Title,
					}
				}
			case "quiz":
				if lesson.Quiz != nil {
					lessonResp.Quiz = &QuizResponseForStudent{
						QuizTitle: lesson.Quiz.Title,
					}
				}

			}

			chapterResp.Lesson = append(chapterResp.Lesson, lessonResp)
		}

		response.Chapters = append(response.Chapters, chapterResp)
	}

	handleSuccess(ctx, response)
}

type CourseDetailsForEnrolledStudent struct {
	Profile               ProfileResponse                     `json:"profile"`
	Course                CourseReponse                       `json:"course"`
	Chapters              []ChapterResponseForEnrolledStudent `json:"chapters"`
	Status                string                              `json:"status"`
	Count                 int                                 `json:"count"`
	Last_viewed_lesson_id uuid.UUID                           `json:"last_viewd_lesson_id"`
	ProgressPercent       float64                             `json:"progress_percent"`
}
type CourseDetailsForAdmin struct {
	Profile  ProfileResponse                     `json:"profile"`
	Course   CourseReponse                       `json:"course"`
	Chapters []ChapterResponseForEnrolledStudent `json:"chapters"`
	Status   string                              `json:"status"`
	Count    int                                 `json:"count"`
}
type ChapterResponseForEnrolledStudent struct {
	ID          uuid.UUID                          `json:"chapter_id"`
	Title       string                             `json:"title"`
	Description string                             `json:"description"`
	Order       int                                `json:"order"`
	Lesson      []LessonResponseForEnrolledStudent `json:"lessons"`
}
type LessonResponseForEnrolledStudent struct {
	ID             uuid.UUID                       `json:"lesson_id"`
	Order          int                             `json:"order"`
	LessonDuration string                          `json:"lesson_duration"`
	LessonType     string                          `json:"type"`
	Video          *VideoResponse                  `json:"video"`
	Pdf            *PdfResponse                    `json:"pdf"`
	Quiz           *QuizResponseForEnrolledStudent `json:"quiz"`
	IsCompleted    bool                            `json:"is_completed"`
}
type QuizResponseForEnrolledStudent struct {
	QuizId      uuid.UUID                            `json:"quiz_id"`
	QuizTitle   string                               `json:"title"`
	Description string                               `json:"description"`
	Question    []QuestionResponseForEnrolledStudent `json:"questions"`
}

type QuestionResponseForEnrolledStudent struct {
	QuestionID    uuid.UUID                          `json:"question_id"`
	QuestionTitle string                             `json:"title"`
	QuestionType  string                             `json:"type"`
	Answers       []AnswerResponseForEnrolledStudent `json:"answers"`
}
type AnswerResponseForEnrolledStudent struct {
	AnswerId uuid.UUID `json:"answer_id"`
	Answer   string    `json:"answer"`
}

func (h *CourseHandler) GetCourseDetailsForEnrolledStudent(ctx *gin.Context) {

	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}
	id := ctx.Param("course_id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	courseDetail, err := h.svc.GetCourseDetailsForEnrolledStudent(ctx, parsedID, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}
	response := CourseDetailsForEnrolledStudent{
		Last_viewed_lesson_id: courseDetail.Last_viewed_lesson_id,
		ProgressPercent:       courseDetail.ProgressPercent,
		Count:                 courseDetail.ChapterCount,
		Profile: ProfileResponse{
			FirstName: courseDetail.Profile.FirstName,
			LastName:  courseDetail.Profile.LastName,
		},
		Course: CourseReponse{
			ID:                  courseDetail.ID,
			CourseTitle:         courseDetail.CourseTitle,
			CategoryName:        courseDetail.CourseCategory.Name,
			CourseLevel:         courseDetail.CourseLevel,
			CourseDescription:   courseDetail.CourseDescription,
			AboutTheCourse:      courseDetail.AboutTheCourse,
			CoursePrerequisites: courseDetail.Prerequisites,
			CoverImage:          courseDetail.CoverImage,
		},
		Chapters: make([]ChapterResponseForEnrolledStudent, 0),
		Status:   courseDetail.Status,
	}

	for _, chapter := range courseDetail.Chapters {
		chapterResp := ChapterResponseForEnrolledStudent{
			ID:          chapter.ID,
			Title:       chapter.Title,
			Description: chapter.Description,
			Order:       chapter.Order,
			Lesson:      make([]LessonResponseForEnrolledStudent, 0),
		}

		for _, lesson := range chapter.Lessons {
			lessonResp := LessonResponseForEnrolledStudent{
				ID:             lesson.ID,
				LessonType:     lesson.LessonType,
				LessonDuration: lesson.Duration,
				Order:          lesson.Order,
				IsCompleted:    lesson.IsCompleted,
			}

			switch lesson.LessonType {
			case "video":
				if lesson.Video != nil {
					lessonResp.Video = &VideoResponse{
						VideoTitle: lesson.Video.Title,
						ContentUrl: lesson.Video.VideoUrl,
						AssetID:    lesson.Video.AssetID,
						PlayBackID: lesson.Video.PlaybackID,
					}
				}
			case "pdf":
				if lesson.Pdf != nil {
					lessonResp.Pdf = &PdfResponse{
						PdfTitle:   lesson.Pdf.Title,
						ContentUrl: lesson.Pdf.PdfUrl,
					}
				}
			case "quiz":
				if lesson.Quiz != nil {
					quizResp := QuizResponseForEnrolledStudent{
						QuizId:      lesson.Quiz.Id,
						QuizTitle:   lesson.Quiz.Title,
						Description: lesson.Quiz.Description,
						Question:    make([]QuestionResponseForEnrolledStudent, 0, len(lesson.Quiz.Questions)),
					}

					for _, question := range lesson.Quiz.Questions {
						questionResp := QuestionResponseForEnrolledStudent{
							QuestionID:    question.Id,
							QuestionTitle: question.Title,
							QuestionType:  question.Type,
							Answers:       make([]AnswerResponseForEnrolledStudent, 0, len(question.Answers)),
						}

						for _, answer := range question.Answers {
							questionResp.Answers = append(questionResp.Answers, AnswerResponseForEnrolledStudent{
								AnswerId: answer.Id,
								Answer:   answer.Answer,
							})
						}

						quizResp.Question = append(quizResp.Question, questionResp)
					}

					lessonResp.Quiz = &quizResp
				}
			}

			chapterResp.Lesson = append(chapterResp.Lesson, lessonResp)
		}

		response.Chapters = append(response.Chapters, chapterResp)
	}

	handleSuccess(ctx, response)
}

func (h *CourseHandler) GetLanguagesAndCategories(ctx *gin.Context) {
	langs, cat, err := h.svc.GetLanguagesAndCategories(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	resp := newLanguageAndCategoryResponse(langs, cat)
	handleSuccess(ctx, resp)

}
func (h *CourseHandler) GetCourseCategories(ctx *gin.Context) {
	cat, err := h.svc.GetCourseCategories(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	resp := newCategoryListResponse(cat)
	handleSuccess(ctx, resp)

}

func (h *CourseHandler) GetCourseListForAdmin(ctx *gin.Context) {

	courseList, err := h.svc.GetCourseListForAdmin(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	var responseData []CourseListResponse
	for _, s := range courseList {
		resp := util.Convert[domain.CourseListForAdmin, CourseListResponse](s)
		responseData = append(responseData, *resp)
	}
	handleSuccess(ctx, responseData)

}
func (h *CourseHandler) GetCourseListForAdminPagination(ctx *gin.Context) {
	pageParam := ctx.DefaultQuery("page", "1")
	sizeParam := ctx.DefaultQuery("size", "10")
	searchTerm := ctx.DefaultQuery("search", "")

	page, err := strconv.ParseUint(pageParam, 10, 64)
	if err != nil || page == 0 {
		page = 1
	}
	size, err := strconv.ParseUint(sizeParam, 10, 64)
	if err != nil || size == 0 {
		size = 10
	}

	courses, total, err := h.svc.GetCourseListForAdminPagination(ctx, searchTerm, page, size)
	if err != nil {
		handleError(ctx, err)
		return
	}

	resp := NewPaginatedCourseListForAdminResponse(courses, page, size, total)
	ctx.JSON(http.StatusOK, resp)

}

func (h *CourseHandler) GetCourseDetailsForAdmin(ctx *gin.Context) {

	id := ctx.Param("course_id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	courseDetail, err := h.svc.GetCourseDetailsForAdmin(ctx, parsedID)
	if err != nil {
		handleError(ctx, err)
		return
	}
	resp := CourseDetailsForAdminResp(courseDetail)

	handleSuccess(ctx, resp)
}

type LessonUpdate struct {
	Id       string             `json:"lesson_id,omitempty"`
	Type     string             `json:"type"`
	Preview  bool               `json:"preview"`
	Duration string             `json:"lesson_duration"`
	Order    int                `json:"order"`
	Video    *VideoRequest      `json:"video"`
	Pdf      *PdfRequest        `json:"pdf"`
	Quiz     *UpdateQuizRequest `json:"quiz"`
}

type ChaptersUpdate struct {
	ChapterId   string         `json:"chapter_id,omitempty"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Order       int            `json:"order"`
	Lessons     []LessonUpdate `json:"lessons"`
}

type UpdateAllCourseChapters struct {
	Chapters           []ChaptersUpdate `json:"chapters"`
	DeletedChapterIds  []string         `json:"deleted_chapter_ids"`
	DeletedLessonIds   []string         `json:"deleted_lesson_ids"`
	DeletedQuestionIds []string         `json:"deleted_question_ids"`
}

func (h *CourseHandler) UpdateAllCourseChapters(ctx *gin.Context) {
	var req UpdateAllCourseChapters

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	courseID := ctx.Param("id")
	parsedCourseID, err := uuid.Parse(courseID)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}
	tokenPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userID := tokenPayload.UserId
	//Now copying the request to domain
	var chapterAgg []domain.UpdateChaptersAggregate

	for _, chap := range req.Chapters {
		var parsedChapterId uuid.UUID

		if chap.ChapterId == "" {
			parsedChapterId = uuid.Nil
		} else {
			parsedChapterId, err = uuid.Parse(chap.ChapterId)
			if err != nil {
				validationError(ctx, domain.ErrInvalidUUID)
				return
			}
		}

		var ChapterLessons []domain.UpdateLessonAggregate

		for _, Lesson := range chap.Lessons {
			var parsedLessonId uuid.UUID
			if Lesson.Id == "" {
				parsedLessonId = uuid.Nil
			} else {
				parsedLessonId, err = uuid.Parse(Lesson.Id)
				if err != nil {
					validationError(ctx, domain.ErrInvalidUUID)
					return
				}
			}

			updateLessonAggregate := &domain.UpdateLessonAggregate{
				Id:       parsedLessonId,
				Type:     Lesson.Type,
				Duration: Lesson.Duration,
				Order:    Lesson.Order,
			}

			switch Lesson.Type {
			case "video":
				if Lesson.Video == nil {
					validationError(ctx, domain.ErrBadVideoRequest)
					return
				}

				updateLessonAggregate.Video = &domain.Video{
					Title:    Lesson.Video.Title,
					VideoUrl: Lesson.Video.VideoUrl,
					UploadID: Lesson.Video.UploadId,
				}

			case "pdf":
				if Lesson.Pdf == nil {
					validationError(ctx, domain.ErrBadPdfRequest)
					return
				}

				updateLessonAggregate.Pdf = &domain.Pdf{
					Title:  Lesson.Pdf.Title,
					PdfUrl: Lesson.Pdf.PdfUrl,
				}
			case "quiz":
				if Lesson.Quiz == nil {
					validationError(ctx, domain.ErrBadQuizRequest)
					return
				}
				var updateQuestionAggregate []domain.UpdateQuestionAggregate

				for _, quesReq := range Lesson.Quiz.Questions {
					var updateAnswer []domain.UpdateAnswer

					for _, ansReq := range quesReq.Answers {

						var parsedAnsId uuid.UUID
						//Lets check if this is new answer or not.
						if ansReq.Id == "" {
							parsedAnsId = uuid.Nil
						} else {
							parsedAnsId, err = uuid.Parse(ansReq.Id)
							if err != nil {
								validationError(ctx, domain.ErrInvalidUUID)
								return
							}
						}

						ans := &domain.UpdateAnswer{
							Id:        parsedAnsId,
							Answer:    ansReq.Answer,
							IsCorrect: ansReq.IsCorrect,
						}

						updateAnswer = append(updateAnswer, *ans)
					}

					var parsedQuesId uuid.UUID

					if quesReq.Id == "" {
						parsedQuesId = uuid.Nil
					} else {
						parsedQuesId, err = uuid.Parse(quesReq.Id)
						if err != nil {
							validationError(ctx, domain.ErrInvalidUUID)
							return
						}
					}

					question := &domain.UpdateQuestionAggregate{
						Id:          parsedQuesId,
						Title:       quesReq.Title,
						Type:        quesReq.Type,
						Explanation: quesReq.Explanation,
						Answers:     updateAnswer,
					}

					updateQuestionAggregate = append(updateQuestionAggregate, *question)
				}
				var parsedQuizId uuid.UUID
				if Lesson.Quiz.Id == nil {
					parsedQuizId = uuid.Nil
				} else {
					parsedQuizId, err = uuid.Parse(*Lesson.Quiz.Id)
					if err != nil {
						validationError(ctx, domain.ErrInvalidUUID)
						return
					}
				}
				updateLessonAggregate.Quiz = &domain.UpdateQuizAggregate{
					Id:           parsedQuizId,
					Title:        Lesson.Quiz.Title,
					Description:  Lesson.Quiz.Description,
					TimeLimit:    Lesson.Quiz.TimeLimit,
					PassingScore: Lesson.Quiz.PassingScore,
					Questions:    updateQuestionAggregate,
				}

			}

			ChapterLessons = append(ChapterLessons, *updateLessonAggregate)
		}

		chapToAdd := &domain.UpdateChaptersAggregate{
			Chapters: domain.Chapters{
				ID:          parsedChapterId,
				Title:       chap.Title,
				Description: chap.Description,
				Order:       chap.Order,
			},
			Lessons: ChapterLessons,
		}

		chapterAgg = append(chapterAgg, *chapToAdd)
	}

	var parsedDeletedQuesIds []uuid.UUID
	for _, Ques := range req.DeletedQuestionIds {
		parsedQues, err := uuid.Parse(Ques)
		if err != nil {
			validationError(ctx, domain.ErrInvalidUUID)
			return
		}
		parsedDeletedQuesIds = append(parsedDeletedQuesIds, parsedQues)
	}

	var deletedLessonsIds []uuid.UUID

	for _, delId := range req.DeletedLessonIds {
		parsedDelLessonId, err := uuid.Parse(delId)
		if err != nil {
			validationError(ctx, domain.ErrInvalidUUID)
			return
		}
		deletedLessonsIds = append(deletedLessonsIds, parsedDelLessonId)
	}

	var deletedChapterIds []uuid.UUID

	for _, delId := range req.DeletedChapterIds {
		parsedDelChapterId, err := uuid.Parse(delId)
		if err != nil {
			validationError(ctx, domain.ErrInvalidUUID)
			return
		}
		deletedChapterIds = append(deletedChapterIds, parsedDelChapterId)
	}

	updateAllChapterAggregate := &domain.UpdateCourseContentAggregate{
		CourseId:           parsedCourseID,
		Chapters:           chapterAgg,
		DeletedChapterIds:  deletedChapterIds,
		DeletedLessonsIds:  deletedLessonsIds,
		DeletedQuestionIds: parsedDeletedQuesIds,
	}
	updateAllChapterAggregate, err = h.svc.UpdateAllCourseChapters(ctx, updateAllChapterAggregate, userID)
	if err != nil {
		handleError(ctx, err)
	}

	courseDuration, err := h.svc.CalculateCourseDuration(ctx, parsedCourseID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	err = h.svc.UpdateCourseDuration(ctx, courseDuration, parsedCourseID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, updateAllChapterAggregate)
}

type UpdateCompleteCourseRequest struct {
	BasicData   UpdateCourseRequest         `json:"basic_data"`
	ContentData UpdateAllCourseChapters     `json:"content_data"`
	PricingData UpdateCoursePricingAndPrice `json:"pricing_data"`
}

func (h *CourseHandler) UpdateCompleteCourse(ctx *gin.Context) {
	var req UpdateCompleteCourseRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return

	}

	courseID := ctx.Param("id")
	parsedCourseID, err := uuid.Parse(courseID)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}
	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}
	tokenPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userID := tokenPayload.UserId

	Course := domain.Courses{
		ID:                parsedCourseID,
		CourseTitle:       req.BasicData.Title,
		CourseDescription: req.BasicData.Description,
		AboutTheCourse:    req.BasicData.AboutTheCourse,
		Prerequisites:     req.BasicData.AddPrerequisite,
		CourseLevel:       strings.ToLower(req.BasicData.Level),
		CoverImage:        req.BasicData.ImageUrl,
		CreatedBy:         userID,
	}

	//Now copying the request to domain
	var chapterAgg []domain.UpdateChaptersAggregate

	for _, chap := range req.ContentData.Chapters {
		var parsedChapterId uuid.UUID

		if chap.ChapterId == "" {
			parsedChapterId = uuid.Nil
		} else {
			parsedChapterId, err = uuid.Parse(chap.ChapterId)
			if err != nil {
				validationError(ctx, domain.ErrInvalidUUID)
				return
			}
		}

		var ChapterLessons []domain.UpdateLessonAggregate

		for _, Lesson := range chap.Lessons {
			var parsedLessonId uuid.UUID
			if Lesson.Id == "" {
				parsedLessonId = uuid.Nil
			} else {
				parsedLessonId, err = uuid.Parse(Lesson.Id)
				if err != nil {
					validationError(ctx, domain.ErrInvalidUUID)
					return
				}
			}

			updateLessonAggregate := &domain.UpdateLessonAggregate{
				Id:       parsedLessonId,
				Type:     Lesson.Type,
				Duration: Lesson.Duration,
				Order:    Lesson.Order,
			}

			switch Lesson.Type {
			case "video":
				if Lesson.Video == nil {
					validationError(ctx, domain.ErrBadVideoRequest)
					return
				}

				updateLessonAggregate.Video = &domain.Video{
					Title:    Lesson.Video.Title,
					VideoUrl: Lesson.Video.VideoUrl,
					UploadID: Lesson.Video.UploadId,
				}

			case "pdf":
				if Lesson.Pdf == nil {
					validationError(ctx, domain.ErrBadPdfRequest)
					return
				}

				updateLessonAggregate.Pdf = &domain.Pdf{
					Title:  Lesson.Pdf.Title,
					PdfUrl: Lesson.Pdf.PdfUrl,
				}
			case "quiz":
				if Lesson.Quiz == nil {
					validationError(ctx, domain.ErrBadQuizRequest)
					return
				}
				var updateQuestionAggregate []domain.UpdateQuestionAggregate

				for _, quesReq := range Lesson.Quiz.Questions {
					var updateAnswer []domain.UpdateAnswer

					for _, ansReq := range quesReq.Answers {

						var parsedAnsId uuid.UUID
						//Lets check if this is new answer or not.
						if ansReq.Id == "" {
							parsedAnsId = uuid.Nil
						} else {
							parsedAnsId, err = uuid.Parse(ansReq.Id)
							if err != nil {
								validationError(ctx, domain.ErrInvalidUUID)
								return
							}
						}

						ans := &domain.UpdateAnswer{
							Id:        parsedAnsId,
							Answer:    ansReq.Answer,
							IsCorrect: ansReq.IsCorrect,
						}

						updateAnswer = append(updateAnswer, *ans)
					}

					var parsedQuesId uuid.UUID

					if quesReq.Id == "" {
						parsedQuesId = uuid.Nil
					} else {
						parsedQuesId, err = uuid.Parse(quesReq.Id)
						if err != nil {
							validationError(ctx, domain.ErrInvalidUUID)
							return
						}
					}

					question := &domain.UpdateQuestionAggregate{
						Id:          parsedQuesId,
						Title:       quesReq.Title,
						Type:        quesReq.Type,
						Explanation: quesReq.Explanation,
						Answers:     updateAnswer,
					}

					updateQuestionAggregate = append(updateQuestionAggregate, *question)
				}
				var parsedQuizId uuid.UUID
				if Lesson.Quiz.Id == nil {
					parsedQuizId = uuid.Nil
				} else {
					parsedQuizId, err = uuid.Parse(*Lesson.Quiz.Id)
					if err != nil {
						validationError(ctx, domain.ErrInvalidUUID)
						return
					}
				}
				updateLessonAggregate.Quiz = &domain.UpdateQuizAggregate{
					Id:           parsedQuizId,
					Title:        Lesson.Quiz.Title,
					Description:  Lesson.Quiz.Description,
					TimeLimit:    Lesson.Quiz.TimeLimit,
					PassingScore: Lesson.Quiz.PassingScore,
					Questions:    updateQuestionAggregate,
				}

			}

			ChapterLessons = append(ChapterLessons, *updateLessonAggregate)
		}

		chapToAdd := &domain.UpdateChaptersAggregate{
			Chapters: domain.Chapters{
				ID:          parsedChapterId,
				Title:       chap.Title,
				Description: chap.Description,
				Order:       chap.Order,
			},
			Lessons: ChapterLessons,
		}

		chapterAgg = append(chapterAgg, *chapToAdd)
	}

	var parsedDeletedQuesIds []uuid.UUID
	for _, Ques := range req.ContentData.DeletedQuestionIds {
		parsedQues, err := uuid.Parse(Ques)
		if err != nil {
			validationError(ctx, domain.ErrInvalidUUID)
			return
		}
		parsedDeletedQuesIds = append(parsedDeletedQuesIds, parsedQues)
	}

	var deletedLessonsIds []uuid.UUID

	for _, delId := range req.ContentData.DeletedLessonIds {
		parsedDelLessonId, err := uuid.Parse(delId)
		if err != nil {
			validationError(ctx, domain.ErrInvalidUUID)
			return
		}
		deletedLessonsIds = append(deletedLessonsIds, parsedDelLessonId)
	}

	var deletedChapterIds []uuid.UUID

	for _, delId := range req.ContentData.DeletedChapterIds {
		parsedDelChapterId, err := uuid.Parse(delId)
		if err != nil {
			validationError(ctx, domain.ErrInvalidUUID)
			return
		}
		deletedChapterIds = append(deletedChapterIds, parsedDelChapterId)
	}

	updateAllChapterAggregate := &domain.UpdateCourseContentAggregate{
		CourseId:           parsedCourseID,
		Chapters:           chapterAgg,
		DeletedChapterIds:  deletedChapterIds,
		DeletedLessonsIds:  deletedLessonsIds,
		DeletedQuestionIds: parsedDeletedQuesIds,
	}

	price := domain.Price{
		CourseID:    parsedCourseID,
		Price:       req.PricingData.Price,
		PricingType: req.PricingData.PricingType,
	}
	meta := extractMeta(ctx)
	meta.UserID = userID

	err = h.svc.UpdateCompleteCourse(ctx,
		&Course,
		req.BasicData.Category,
		updateAllChapterAggregate,
		&price,
		userID,
		parsedCourseID,
		&meta)

	if err != nil {
		handleError(ctx, err)
	}

	courseDuration, err := h.svc.CalculateCourseDuration(ctx, parsedCourseID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	err = h.svc.UpdateCourseDuration(ctx, courseDuration, parsedCourseID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}
func (h *CourseHandler) GetInstructorStats(ctx *gin.Context) {
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}

	stats, err := h.svc.GetInstructorCourseStats(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	resp := NewCourseStatsResponse(stats)
	handleSuccess(ctx, resp)
}
