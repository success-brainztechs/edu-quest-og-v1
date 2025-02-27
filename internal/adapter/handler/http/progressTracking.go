package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type ProgressTrackingHandler struct {
	svc port.ProgressTrackingService
}

func NewProgressTrackinghandler(service port.ProgressTrackingService) *ProgressTrackingHandler {
	return &ProgressTrackingHandler{svc: service}
}

type LessonProgressRequest struct {
	LessonId uuid.UUID `json:"lesson_id"`
	CourseId uuid.UUID `json:"course_id"`
}

func (h *ProgressTrackingHandler) MarkLessonAsComplete(ctx *gin.Context) {
	var req LessonProgressRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {

		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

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

	p1 := domain.User_Lesson_Progress{
		UserId:   userPayload.UserId,
		CourseId: req.CourseId,
		LessonId: req.LessonId,
	}
	progressed_lesson, err := h.svc.InsertForLessonProgress(ctx, &p1)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{
		"lesson_id": progressed_lesson.ID,
		"message":   "Lesson Marked Complete",
	})

}
