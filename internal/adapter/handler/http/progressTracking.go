package http

import (
	"net/http"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProgressTrackingHandler struct {
	svc port.ProgressTrackingService
}

func NewProgressTrackinghandler(service port.ProgressTrackingService) *ProgressTrackingHandler {
	return &ProgressTrackingHandler{svc: service}
}

func (h *ProgressTrackingHandler) GetCourseProgressPercent(ctx *gin.Context) {

	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}
	userPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}
	course_id := ctx.Param("course_id")

	parseId, err := uuid.Parse(course_id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	p1 := domain.UserCourseProgress{
		UserId:   userPayload.UserId,
		CourseID: parseId,
	}
	percent, err := h.svc.GetProgressPercentage(ctx, &p1)

	if err != nil {
		handleError(ctx, err)
		return
	}
	ctx.JSON(200, gin.H{
		"progresspercent": percent.ProgressPercentage,
	})

}

type updateLastAccessedAtRequest struct {
	LessonId string `json:"last_accessed_lesson_id"`
}

func (h *ProgressTrackingHandler) UpdateLastAccessedTimeStamp(ctx *gin.Context) {

	var req updateLastAccessedAtRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}
	userPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}
	course_id := ctx.Param("course_id")

	parseId, err := uuid.Parse(course_id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}
	parselessonID, err := uuid.Parse(req.LessonId)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	p1 := domain.UserCourseProgress{
		UserId:               userPayload.UserId,
		CourseID:             parseId,
		LastAccessedLessonID: &parselessonID,
	}
	err = h.svc.UpdateUserCourseProgressTimeStamp(ctx, &p1)

	if err != nil {
		handleError(ctx, err)
		return
	}
	ctx.JSON(200, gin.H{
		"lesson_id": req.LessonId,
		"message":   "Timestamp updateddd",
	})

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

	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}
	userPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}

	p1 := domain.UserLessonProgress{
		UserId:   userPayload.UserId,
		CourseId: req.CourseId,
		LessonId: req.LessonId,
	}
	progressed_lesson, err := h.svc.InsertForLessonProgress(ctx, &p1)

	if err != nil {
		handleError(ctx, err)
		return
	}
	ctx.JSON(200, gin.H{
		"lesson_id": progressed_lesson.ID,
		"message":   "Lesson Marked Complete",
	})

}

func (h *ProgressTrackingHandler) GetCourseStats(ctx *gin.Context) {

	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}
	userPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}

	stats, err := h.svc.StudentProfileStats(ctx, userPayload.UserId)

	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, stats)

}
