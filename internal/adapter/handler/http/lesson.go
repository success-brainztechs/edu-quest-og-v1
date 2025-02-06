package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type LessonHandler struct {
	svc port.LessonService
}

func NewLessonHandler(service port.LessonService) *LessonHandler {
	return &LessonHandler{svc: service}
}

type VideoRequest struct {
	Id       *string `json:"ïd,omitempty"`
	Title    string  `json:"title"`
	VideoUrl string  `json:"content_url"`
}
type PdfRequest struct {
	Id     *string `json:"ïd,omitempty"`
	Title  string  `json:"title"`
	PdfUrl string  `json:"content_url"`
}
type QuizRequest struct {
	Id      *string `json:"ïd,omitempty"`
	Title   string  `json:"title"`
	QuizUrl string  `json:"content_url"`
}

type NewLessonRequest struct {
	Type  string        `json:"type"`
	Order int           `json:"order"`
	Video *VideoRequest `json:"video"`
	Pdf   *PdfRequest   `json:"pdf"`
	Quiz  *QuizRequest  `json:"quiz"`
}

func (h *LessonHandler) CreateLesson(ctx *gin.Context) {
	var req NewLessonRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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
			Id:       uuid.New(),
			Quiz_url: req.Quiz.QuizUrl,
			Title:    req.Quiz.Title,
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
		Quiz:    &quiz,
	}

	newLesson, err := h.svc.Newlesson(ctx, lessonAggregate)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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

	if req.Video != nil {
		lessonAggregate.Video = &domain.Video{
			Title:    req.Video.Title,
			VideoUrl: req.Video.VideoUrl,
		}
	}
	if req.Pdf != nil {
		lessonAggregate.Pdf = &domain.Pdf{
			Title:  req.Pdf.Title,
			PdfUrl: req.Pdf.PdfUrl,
		}
	}
	if req.Quiz != nil {
		lessonAggregate.Quiz = &domain.Quiz{
			Title:    req.Quiz.Title,
			Quiz_url: req.Quiz.QuizUrl,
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

	ctx.JSON(200, gin.H{"message": "Lesson deleted successfully"})
}
