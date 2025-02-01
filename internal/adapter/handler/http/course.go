package http

import (
	"fmt"
	"net/http"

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

	fmt.Println("Received Update Request:", req)

	Course := domain.Courses{
		ID:                parsedID,
		CourseTitle:       req.Title,
		CourseDescription: req.Description,
		CourseLevel:       req.Level,
		CoverImage:        req.ImageUrt,
	}

	fmt.Println("Sending to Service Layer:", Course)

	courseUpdated, err := h.svc.UpdateCourse(ctx, &Course, req.Category)
	fmt.Print(courseUpdated)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	fmt.Println("Update Successful:", courseUpdated)

	ctx.JSON(200, gin.H{
		"course_id": courseUpdated.ID,
		"message":   "Course updated Successfully",
	})

}

type CourseResponse struct {
	ID           uuid.UUID         `json:"course_id"`
	CourseTitle  string            `json:"title"`
	CategoryName string            `json:"category"`
	CourseLevel  string            `json:"level"`
	CoverImage   string            `json:"image_url"`
	Chapters     []ChapterResponse `json:"chapters"`
}

// Define a response struct for chapters with only the required fields
type ChapterResponse struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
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
		ctx.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// response := CourseResponse{
	// 	ID:           courseDetail.ID,
	// 	CourseTitle:  courseDetail.CourseTitle,
	// 	CourseLevel:  courseDetail.CourseLevel,
	// 	CoverImage:   courseDetail.CoverImage,
	// 	CategoryName: courseDetail.CategoryName,
	// }

	// // Filter only necessary chapter fields
	// for _, chapter := range courseDetail.Chapter {
	// 	response.Chapters = append(response.Chapters, ChapterResponse{
	// 		ID:          chapter.ID,
	// 		Title:       chapter.Title,
	// 		Description: chapter.Description,
	// 	})
	// }
	ctx.JSON(http.StatusOK, courseDetail)
}
