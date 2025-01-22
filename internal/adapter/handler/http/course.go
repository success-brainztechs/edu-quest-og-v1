package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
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
