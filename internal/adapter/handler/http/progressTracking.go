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

func (h *ProgressTrackingHandler) GetCourseProgressPercent(ctx *gin.Context) {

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

	course_id := ctx.Param("course_id")

	parseId, err := uuid.Parse(course_id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	p1 := domain.User_Course_Progress{
		UserId:   userPayload.UserId,
		CourseID: parseId,
	}
	percent, err := h.svc.GetProgressPercentage(ctx, &p1)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error thisss": err.Error()})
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

	course_id := ctx.Param("course_id")

	parseId, err := uuid.Parse(course_id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}
	parselessonID, err := uuid.Parse(req.LessonId)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	p1 := domain.User_Course_Progress{
		UserId:               userPayload.UserId,
		CourseID:             parseId,
		LastAccessedLessonID: parselessonID,
	}
	err = h.svc.UpdateUserCourseProgressTimeStamp(ctx, &p1)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error thisss": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{
		"lesson_id": req.LessonId,

		"message": "Timestamp updateddd",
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

type ChapterProgressRequest struct {
	UserId   uuid.UUID
	LessonId uuid.UUID `json:"lesson_id"`
}

func (h *ProgressTrackingHandler) IsChapterComplete(ctx *gin.Context) {
	var req ChapterProgressRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {

		ctx.JSON(http.StatusBadRequest, gin.H{"error this": err.Error()})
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
		LessonId: req.LessonId,
	}
	isFinished, err := h.svc.IsChapterCompleted(ctx, &p1)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{
		"chapter_completed": isFinished,
	})

}
