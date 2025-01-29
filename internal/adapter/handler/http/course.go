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
