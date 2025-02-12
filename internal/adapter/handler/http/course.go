package http

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type CourseHandler struct {
	svc port.CourseService
}

func NewCourseHandler(service port.CourseService) *CourseHandler {
	return &CourseHandler{svc: service}
}

type NewCourseRequest struct {
	Title       string `json:"title"`
	Category    string `json:"category"`
	Level       string `json:"level"`
	Description string `json:"description"`
	ImageUrt    string `json:"image_url"`
}

func (h *CourseHandler) CreateCourse(ctx *gin.Context) {

	var req NewCourseRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error()})

	}
	token := authorizationPayloadKey
	payload := getAuthPayload(ctx, token)
	Course := domain.Courses{
		CourseTitle:       req.Title,
		CourseDescription: req.Description,
		CourseLevel:       req.Level,
		CoverImage:        req.ImageUrt,
		CreatedBy:         payload.UserId,
	}

	courseCategory := domain.CourseCategory{
		Name: req.Category,
	}
	courseAggregate := domain.CourseAggegate{
		Courses:        Course,
		CourseCategory: &courseCategory,
	}

	_, err := h.svc.RegisterCourse(ctx, &courseAggregate)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{
		"course_id": courseAggregate.Courses.ID,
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
			"course_id": c.ID,
			"title":     c.CourseTitle,
			"status":    c.Status,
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
		CourseLevel:       req.Level,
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
type CourseReponse struct {
	ID                uuid.UUID `json:"course_id"`
	CourseTitle       string    `json:"title"`
	CategoryName      string    `json:"category"`
	CourseLevel       string    `json:"level"`
	CourseDescription string    `json:"description"`
	CoverImage        string    `json:"image_url"`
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
	Video      *VideoResponse `json:"video"`
	Pdf        *PdfResponse   `json:"pdf"`
}
type VideoResponse struct {
	VideoTitle string `json:"title"`
	ContentUrl string `json:"content_url"`
}
type PdfResponse struct {
	PdfTitle   string `json:"title"`
	ContentUrl string `json:"content_url"`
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
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid UUID format",
		})
		return
	}

	courseDetail, err := h.svc.GetDetailCourse(ctx, userPayload.UserId, parsedID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Build response
	response := CourseResponse{
		Course: CourseReponse{
			ID:                courseDetail.ID,
			CourseTitle:       courseDetail.CourseTitle,
			CategoryName:      courseDetail.CourseCategory.Name,
			CourseLevel:       courseDetail.CourseLevel,
			CourseDescription: courseDetail.CourseDescription,
			CoverImage:        courseDetail.CoverImage,
		},
		Chapters: make([]ChapterResponse, 0),
		Status:   courseDetail.Status,
	}

	// Map chapters & lessons
	for _, chapter := range courseDetail.Chapters {
		chapterResp := ChapterResponse{
			ID:          chapter.ID,
			Title:       chapter.Title,
			Description: chapter.Description,
			Order:       chapter.Order,
			Lesson:      make([]LessonResponse, 0),
		}

		for _, lesson := range chapter.Lessons {

			lessonResp := LessonResponse{
				ID:         lesson.ID,
				LessonType: lesson.LessonType,
				Order:      lesson.Order,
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

			}

			chapterResp.Lesson = append(chapterResp.Lesson, lessonResp)
		}

		response.Chapters = append(response.Chapters, chapterResp)
	}

	ctx.JSON(http.StatusOK, response)
}

type UpdateCourseStatus struct {
	Status string `json:"status"`
}

func (h *CourseHandler) UpdateCourseStatus(ctx *gin.Context) {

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

	err = h.svc.UpdateCourseStatus(ctx, req.Status, parsedID)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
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
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{"DeletedCourse": parseId})

}

func (h *CourseHandler) GetAllCourse(ctx *gin.Context) {

	category := ctx.Query("category_id")
	print(category)
	userID := ctx.Query("instructor_id")
	page_no := ctx.Query("page_no")

	parsedpage, _ := strconv.ParseUint(page_no, 0, 64)

	size := ctx.Query("size")
	parsedsize, _ := strconv.ParseUint(size, 0, 64)

	courses, err := h.svc.GetAllCourse(ctx, category, userID, parsedpage, parsedsize)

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
		"courses_list": response,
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
