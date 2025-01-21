package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type CourseHandler struct {
	svc port.CouseService
}

func NewCourseHandler(service port.CouseService) *CourseHandler {
	return &CourseHandler{svc: service}
}

type NewCourseRequest struct {
	Title       string    `json:"title"`
	Category    string    `json:"category"`
	Level       string    `json:"level"`
	Description string    `json:"description"`
	ImageUrt    string    `json:"image_url"`
	CreatedBy   uuid.UUID `json:"user_id"`
}

func (h *CourseHandler) RegisterCourse(ctx *gin.Context) {

	var req NewCourseRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error()})

	}
	Course := domain.Courses{
		CourseTitle:       req.Title,
		CourseDescription: req.Description,
		CourseLevel:       req.Level,
		CoverImage:        req.ImageUrt,
		CreatedBy:         req.CreatedBy,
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
		"user_id": courseAggregate.Courses.ID,
		"Message": "COurse Created Successfully",
	})

}
