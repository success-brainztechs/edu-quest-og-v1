package http

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CourseHandler struct {
	svc port.CourseService
}

func NewCourseHandler(service port.CourseService) *CourseHandler {
	return &CourseHandler{svc: service}
}

type NewCourseRequest struct {
	Title       string `json:"title"  binding:"required,min=3" `
	Category    string `json:"category" binding:"required"`
	Level       string `json:"level" binding:"required,oneof=Beginner Intermediate Advance"`
	Description string `json:"description" binding:"required,min=10"`
	ImageUrl    string `json:"image_url" binding:"required"`
}

func (h *CourseHandler) CreateCourse(ctx *gin.Context) {

	var req NewCourseRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {

		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": errors})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": errors})
		return

	}
	token := authorizationPayloadKey
	payload := getAuthPayload(ctx, token)
	fmt.Println("this is the payload", payload)
	Course := domain.Courses{
		CourseTitle:       req.Title,
		CourseDescription: req.Description,
		CourseLevel:       strings.ToLower(req.Level),
		CoverImage:        req.ImageUrl,
		CreatedBy:         payload.UserId,
	}

	courseCategory := domain.CourseCategory{
		Name: req.Category,
	}
	courseAggregate := domain.CourseAggegate{
		Courses:        Course,
		CourseCategory: &courseCategory,
	}

	c, err := h.svc.RegisterCourse(ctx, &courseAggregate)
	if err != nil {
		if err == domain.ErrDataNotFound {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid category. Please select a valid category"})
			return
		}
		if err == domain.ErrConflictingData {
			ctx.JSON(http.StatusConflict, gin.H{"error": "Course already exists. Please change the title of the course."})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{
		"course_id": c.Courses.ID,
		"message":   "Course Created Successfully",
	})

}

func (h *CourseHandler) GetCourse(ctx *gin.Context) {

	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization payload"})
		return
	}

	course := &domain.Courses{
		CreatedBy: userPayload.UserId,
	}

	c, err := h.svc.GetCourse(ctx, course)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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

	ctx.JSON(200, response)
}

type UpdateCourseRequest struct {
	Title       string `json:"title"`
	Category    string `json:"category"`
	Level       string `json:"level"`
	Description string `json:"description"`
	ImageUrt    string `json:"image_url"`
}

func (h *CourseHandler) UpdateCourse(ctx *gin.Context) {

	var req UpdateCourseRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error()})

	}
	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		// Handle invalid UUID
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid UUID format",
		})
		return
	}

	Course := domain.Courses{
		ID:                parsedID,
		CourseTitle:       req.Title,
		CourseDescription: req.Description,
		CourseLevel:       strings.ToLower(req.Level),
		CoverImage:        req.ImageUrt,
	}

	courseUpdated, err := h.svc.UpdateCourse(ctx, &Course, req.Category)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{
		"course_id": courseUpdated.ID,
		"message":   "Course updated Successfully",
	})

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
	VideoTitle string `json:"title"`
	ContentUrl string `json:"content_url"`
}
type PdfResponse struct {
	PdfTitle   string `json:"title"`
	ContentUrl string `json:"content_url"`
}
type QuizResponse struct {
	QuizId      uuid.UUID          `json:"quiz_id"`
	QuizTitle   string             `json:"title"`
	Description string             `json:"description"`
	Question    []QuestionResponse `json:"questions"`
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
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization payload"})
		return
	}

	id := ctx.Param("id")
	parsedID, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	courseDetail, err := h.svc.GetDetailCourse(ctx, userPayload.UserId, parsedID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := CourseResponse{
		Course: CourseReponse{
			ID:                courseDetail.CourseAggegate.Courses.ID,
			CourseTitle:       courseDetail.CourseAggegate.Courses.CourseTitle,
			CategoryName:      courseDetail.CourseAggegate.CourseCategory.Name,
			CourseLevel:       courseDetail.CourseAggegate.Courses.CourseLevel,
			CourseDescription: courseDetail.CourseAggegate.Courses.CourseDescription,
			CoverImage:        courseDetail.CourseAggegate.Courses.CoverImage,
			Price:             courseDetail.Price,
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
				Preview:    lesson.Lessons.Preview,
			}

			// Handle video content
			if lesson.Video != nil {
				lessonResp.Video = &VideoResponse{
					VideoTitle: lesson.Video.Title,
					ContentUrl: lesson.Video.VideoUrl,
				}
			}

			// Handle PDF content
			if lesson.Pdf != nil {
				lessonResp.Pdf = &PdfResponse{
					PdfTitle:   lesson.Pdf.Title,
					ContentUrl: lesson.Pdf.PdfUrl,
				}
			}

			// Handle quiz content
			if lesson.Quiz != nil {
				quizResp := QuizResponse{
					QuizId:      lesson.Quiz.Id,
					QuizTitle:   lesson.Quiz.Title,
					Description: lesson.Quiz.Description,
					Question:    make([]QuestionResponse, 0, len(lesson.Quiz.Questions)),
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

	ctx.JSON(http.StatusOK, response)
}

type UpdateCourseStatus struct {
	Status string `json:"status"`
	Price  string `json:"price" `
}

func (h *CourseHandler) UpdateCourseStatusAndPrice(ctx *gin.Context) {

	var req UpdateCourseStatus

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error()})

	}

	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid UUID format",
		})
		return
	}

	if req.Status != "" {

		err = h.svc.UpdateCourseStatus(ctx, req.Status, parsedID)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	if req.Price != "" {

		parsePrice, err := strconv.ParseFloat(req.Price, 64)

		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
		}

		err = h.svc.UpdateCoursePrice(ctx, parsePrice, parsedID)
		if err != nil {

			ctx.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

		}

	}
	ctx.JSON(http.StatusOK, gin.H{
		"status": "status changed",
	})
}

func (h *CourseHandler) DeleteCourse(ctx *gin.Context) {

	cid := ctx.Param("id")

	parseId, err := uuid.Parse(cid)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}
	err = h.svc.DeleteCourse(ctx, parseId)
	if err != nil {
		if err == domain.ErrDataNotFound {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{"DeletedCourse": parseId})

}

func (h *CourseHandler) GetSingleDetailOfCourse(ctx *gin.Context) {

	id := ctx.Param("course_id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid UUID format",
		})
		return
	}

	c, err := h.svc.GetOneCourse(ctx, parsedID)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{
		"course_id":       c.ID,
		"title":           c.CourseTitle,
		"instructor_name": c.Profile,
		"price":           c.Price,
		"rating":          c.Rating,
		"image":           c.CoverImage,
		"category":        c.Category,
	})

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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	response := make([]gin.H, 0)
	for _, c := range courses {
		response = append(response, gin.H{

			"course_id":       c.ID,
			"title":           c.CourseTitle,
			"instructor_name": c.Profile,
			"price":           c.Price,
			"rating":          c.Rating,
			"image":           c.CoverImage,
			"category":        c.Category,
		})
	}

	ctx.JSON(200, gin.H{
		"data":        response,
		"size":        size,
		"page":        page_no,
		"total_count": total_count,
	})

}

func (h *CourseHandler) GetAllCategory(ctx *gin.Context) {

	category_name, err := h.svc.GetCategoryName(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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

	ctx.JSON(200, response)

}

func (h *CourseHandler) GetInstructorNames(ctx *gin.Context) {

	instructor, err := h.svc.GetInstructorNameOfPublishedCourse(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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

	ctx.JSON(200, response)

}

type CourseDetailsForStudent struct {
	Profile  ProfileResponse             `json:"profile"`
	Course   CourseReponse               `json:"course"`
	Chapters []ChapterResponseForStudent `json:"chapters"`
	Status   string                      `json:"status"`
	Count    int
}

type ProfileResponse struct {
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	Designation string    `json:"designation"`
	UserID      uuid.UUID `json:"user_id"`
}
type CourseReponse struct {
	ID                uuid.UUID `json:"course_id"`
	CourseTitle       string    `json:"title"`
	CategoryName      string    `json:"category"`
	CourseLevel       string    `json:"level"`
	CourseDescription string    `json:"description"`
	CoverImage        string    `json:"image_url"`
	Price             float64   `json:"price"`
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
}
type PdfResponsForStudentForStudent struct {
	PdfTitle string `json:"title"`
}

func (h *CourseHandler) GetCourseDetailsForStudent(ctx *gin.Context) {

	id := ctx.Param("course_id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid UUID format",
		})
		return
	}

	courseDetail, err := h.svc.GetCourseDetailsForStudent(ctx, parsedID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Build response
	response := CourseDetailsForStudent{
		Count: courseDetail.ChapterCount,
		Profile: ProfileResponse{
			FirstName:   courseDetail.Profile.FirstName,
			LastName:    courseDetail.Profile.LastName,
			Designation: courseDetail.Profile.Designation,
			UserID:      courseDetail.CreatedBy,
		},
		Course: CourseReponse{
			ID: courseDetail.ID,

			CourseTitle:       courseDetail.CourseTitle,
			CategoryName:      courseDetail.CourseCategory.Name,
			CourseLevel:       courseDetail.CourseLevel,
			CourseDescription: courseDetail.CourseDescription,
			CoverImage:        courseDetail.CoverImage,
			Price:             courseDetail.Price,
		},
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
			}

			switch lesson.LessonType {
			case "video":
				if lesson.Video != nil {
					lessonResp.Video = &VideoResponsForStudentForStudent{
						VideoTitle: lesson.Video.Title,
						VideoURL:   lesson.Video.VideoUrl,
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

	ctx.JSON(http.StatusOK, response)
}

type CourseDetailsForEnrolledStudent struct {
	Profile               ProfileResponse                     `json:"profile"`
	Course                CourseReponse                       `json:"course"`
	Chapters              []ChapterResponseForEnrolledStudent `json:"chapters"`
	Status                string                              `json:"status"`
	Count                 int                                 `json:"count"`
	Last_viewed_lesson_id *string                             `json:"last_viewd_lesson_id"`
}
type ChapterResponseForEnrolledStudent struct {
	ID          uuid.UUID                          `json:"chapter_id"`
	Title       string                             `json:"title"`
	Description string                             `json:"description"`
	Order       int                                `json:"order"`
	Lesson      []LessonResponseForEnrolledStudent `json:"lessons"`
}
type LessonResponseForEnrolledStudent struct {
	ID          uuid.UUID                       `json:"lesson_id"`
	Order       int                             `json:"order"`
	LessonType  string                          `json:"type"`
	Video       *VideoResponse                  `json:"video"`
	Pdf         *PdfResponse                    `json:"pdf"`
	Quiz        *QuizResponseForEnrolledStudent `json:"quiz"`
	IsCompleted bool                            `json:"is_completed"`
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
		ctx.JSON(http.StatusUnauthorized, gin.H{"error this": "Unauthorized"})
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization payload"})
		return
	}
	id := ctx.Param("course_id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid UUID format",
		})
		return
	}

	courseDetail, err := h.svc.GetCourseDetailsForEnrolledStudent(ctx, parsedID, userPayload.UserId)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Build response
	response := CourseDetailsForEnrolledStudent{
		Last_viewed_lesson_id: func() *string {
			if courseDetail.Last_viewed_lesson_id == uuid.Nil {
				return nil
			}

			str := courseDetail.Last_viewed_lesson_id.String()
			return &str
		}(),
		Count: courseDetail.ChapterCount,
		Profile: ProfileResponse{
			FirstName:   courseDetail.Profile.FirstName,
			LastName:    courseDetail.Profile.LastName,
			Designation: courseDetail.Profile.Designation,
		},
		Course: CourseReponse{
			ID:                courseDetail.ID,
			CourseTitle:       courseDetail.CourseTitle,
			CategoryName:      courseDetail.CourseCategory.Name,
			CourseLevel:       courseDetail.CourseLevel,
			CourseDescription: courseDetail.CourseDescription,
			CoverImage:        courseDetail.CoverImage,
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
				ID:          lesson.ID,
				LessonType:  lesson.LessonType,
				Order:       lesson.Order,
				IsCompleted: lesson.IsCompleted,
			}

			switch lesson.LessonType {
			case "video":
				if lesson.Video != nil {
					lessonResp.Video = &VideoResponse{
						VideoTitle: lesson.Video.Title,
						ContentUrl: lesson.Video.VideoUrl,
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

	ctx.JSON(http.StatusOK, response)
}
