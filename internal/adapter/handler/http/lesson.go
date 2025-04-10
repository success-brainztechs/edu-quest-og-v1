package http

import (
	"net/http"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type LessonHandler struct {
	svc port.LessonService
}

func NewLessonHandler(service port.LessonService) *LessonHandler {
	return &LessonHandler{svc: service}
}

type VideoRequest struct {
	Id       *string `json:"ïd,omitempty"`
	Title    string  `json:"title"  binding:"required,min=3" `
	VideoUrl string  `json:"content_url" binding:"required"`
}
type PdfRequest struct {
	Id     *string `json:"ïd,omitempty"`
	Title  string  `json:"title"  binding:"required,min=3" `
	PdfUrl string  `json:"content_url" binding:"required"`
}
type QuizRequest struct {
	Id          *string `json:"ïd,omitempty"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
}

type NewLessonRequest struct {
	Type  string        `json:"type" binding:"required"`
	Order int           `json:"order"`
	Video *VideoRequest `json:"video"`
	Pdf   *PdfRequest   `json:"pdf"`
	Quiz  *QuizRequest  `json:"quiz"`
}

func (h *LessonHandler) CreateLesson(ctx *gin.Context) {
	var req NewLessonRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": errors})
			return
		}

		ctx.JSON(http.StatusBadRequest, gin.H{
			"error ": errors})
		return

	}

	cid := ctx.Param("chapter_id")
	parsedID, err := uuid.Parse(cid)
	if err != nil {

		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	var video domain.Video
	var pdf domain.Pdf
	var quiz domain.Quiz
	var quizAgg domain.QuizAggregate

	switch req.Type {
	case "video":
		if req.Video == nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "video_request is required for type 'video'"})
			return
		}
		video = domain.Video{
			Id:       uuid.New(),
			VideoUrl: req.Video.VideoUrl,
			Title:    req.Video.Title,
		}
	case "pdf":
		if req.Pdf == nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "pdf_request is required for type 'pdf'"})
			return
		}
		pdf = domain.Pdf{
			Id:     uuid.New(),
			PdfUrl: req.Pdf.PdfUrl,
			Title:  req.Pdf.Title,
		}
	case "quiz":
		if req.Quiz == nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "quiz_request is required for type 'quiz'"})
			return
		}
		quiz = domain.Quiz{

			Id:          uuid.New(),
			Description: req.Quiz.Description,
			Title:       req.Quiz.Title,
		}
		quizAgg = domain.QuizAggregate{
			Quiz: quiz,
		}

	default:
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid lesson type"})
		return
	}

	lesson := domain.Lessons{
		ChapterID:  parsedID,
		LessonType: req.Type,
		Order:      req.Order,
	}

	lessonAggregate := &domain.LessonAggregate{
		Lessons: lesson,
		Video:   &video,
		Pdf:     &pdf,
		Quiz:    &quizAgg,
	}

	newLesson, err := h.svc.Newlesson(ctx, lessonAggregate)
	if err != nil {
		if err == domain.ErrConflictingData {
			ctx.JSON(http.StatusConflict, gin.H{"error": "lesson with the same title already exists in this chapter"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if newLesson.LessonType == "quiz" {
		ctx.JSON(http.StatusOK, gin.H{
			"lesson_id": newLesson.ID,
			"quiz_id":   newLesson.QuizID,
			"message":   "Lesson created successfully",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"lesson_id": newLesson.ID,
		"message":   "Lesson Created Successfully",
	})
}

type UpdateLessonRequest struct {
	Type  string        `json:"type"`
	Video *VideoRequest `json:"video"`
	Pdf   *PdfRequest   `json:"pdf"`
	Quiz  *QuizRequest  `json:"quiz"`
}

func (lh *LessonHandler) UpdateLesson(ctx *gin.Context) {
	var req UpdateLessonRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	lid := ctx.Param("lesson_id")
	parsedLessonID, err := uuid.Parse(lid)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}
	lesson := domain.Lessons{
		ID:         parsedLessonID,
		LessonType: req.Type,
	}

	lessonAggregate := &domain.LessonAggregate{
		Lessons: lesson,
	}
	switch req.Type {
	case "video":
		if req.Video == nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "video_request is required for type 'video'"})
			return
		}
		lessonAggregate.Video = &domain.Video{
			Title:    req.Video.Title,
			VideoUrl: req.Video.VideoUrl,
		}

	case "pdf":
		if req.Pdf == nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "pdf_request is required for type 'pdf'"})
			return
		}
		lessonAggregate.Pdf = &domain.Pdf{
			Title: req.Pdf.Title,

			PdfUrl: req.Pdf.PdfUrl,
		}
	case "quiz":
		if req.Quiz == nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "quiz_request is required for type 'quiz'"})
			return
		}
		update_quiz := domain.Quiz{
			Title:       req.Quiz.Title,
			Description: req.Quiz.Description,
		}
		lessonAggregate.Quiz = &domain.QuizAggregate{
			Quiz: update_quiz,
		}

	}

	updatedLesson, err := lh.svc.UpdateLesson(ctx, lessonAggregate)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error this": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{
		"lesson_id": updatedLesson.ID,
		"message":   "Update Successfully",
	})

}

type LessonPreviewRequest struct {
	LessonID uuid.UUID `json:"lesson_id"`
	Preview  bool      `json:"preview"`
}

func (lh *LessonHandler) UpdateLessonPreview(ctx *gin.Context) {
	var req LessonPreviewRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	lid := ctx.Param("lesson_id")

	parsedLessonID, err := uuid.Parse(lid)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	err = lh.svc.UpdateLessonPreview(ctx, req.Preview, parsedLessonID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return

	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Preview Updated",
	})
}

func (lh *LessonHandler) DeleteLesson(ctx *gin.Context) {

	//var lesson *domain.Lessons

	lid := ctx.Param("lesson_id")
	parsedLessonID, err := uuid.Parse(lid)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	lesson := &domain.Lessons{
		ID: parsedLessonID,
	}

	err = lh.svc.DeleteLesson(ctx, lesson)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusNoContent, gin.H{"message": "Lesson deleted successfully"})
}

type UpdateLessonOrderRequest struct {
	LessonIDs []uuid.UUID `json:"lesson_ids"`
}

func (lh *LessonHandler) ReorderLesson(ctx *gin.Context) {

	var req UpdateLessonOrderRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := lh.svc.UpdateLessonOrder(ctx, req.LessonIDs)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return

	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Reordered Lessons",
	})

}
