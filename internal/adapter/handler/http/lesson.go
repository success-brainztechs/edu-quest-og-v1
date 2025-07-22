package http

import (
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
			validationError(ctx, err)
			return
		}

		validationError(ctx, err)
		return

	}

	cid := ctx.Param("chapter_id")
	parsedID, err := uuid.Parse(cid)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	var video domain.Video
	var pdf domain.Pdf
	var quiz domain.Quiz
	var quizAgg domain.QuizAggregate

	switch req.Type {
	case "video":
		if req.Video == nil {
			validationError(ctx, domain.ErrBadVideoRequest)
			return
		}
		video = domain.Video{
			Id:       uuid.New(),
			VideoUrl: req.Video.VideoUrl,
			Title:    req.Video.Title,
		}
	case "pdf":
		if req.Pdf == nil {
			validationError(ctx, domain.ErrBadPdfRequest)
			return
		}
		pdf = domain.Pdf{
			Id:     uuid.New(),
			PdfUrl: req.Pdf.PdfUrl,
			Title:  req.Pdf.Title,
		}
	case "quiz":
		if req.Quiz == nil {

			validationError(ctx, domain.ErrBadQuizRequest)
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
		validationError(ctx, err)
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
		handleError(ctx, err)
		return
	}

	if newLesson.LessonType == "quiz" {
		resp := createQuizLessonResponse(newLesson)
		handleSuccess(ctx, resp)
		return

	}

	resp := createLessonResponse(newLesson)
	handleSuccess(ctx, resp)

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
		validationError(ctx, err)
		return
	}

	lid := ctx.Param("lesson_id")
	parsedLessonID, err := uuid.Parse(lid)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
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
			validationError(ctx, domain.ErrBadVideoRequest)
			return
		}
		lessonAggregate.Video = &domain.Video{
			Title:    req.Video.Title,
			VideoUrl: req.Video.VideoUrl,
		}

	case "pdf":
		if req.Pdf == nil {
			validationError(ctx, domain.ErrBadPdfRequest)
			return
		}
		lessonAggregate.Pdf = &domain.Pdf{
			Title: req.Pdf.Title,

			PdfUrl: req.Pdf.PdfUrl,
		}
	case "quiz":
		if req.Quiz == nil {
			validationError(ctx, domain.ErrBadQuizRequest)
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
		handleError(ctx, err)
		return
	}
	resp := updateLessonResponse(updatedLesson)

	handleSuccess(ctx, resp)

}

type LessonPreviewRequest struct {
	LessonID uuid.UUID `json:"lesson_id"`
	Preview  bool      `json:"preview"`
}

func (lh *LessonHandler) UpdateLessonPreview(ctx *gin.Context) {
	var req LessonPreviewRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	lid := ctx.Param("lesson_id")

	parsedLessonID, err := uuid.Parse(lid)
	if err != nil {
		validationError(ctx, err)
		return
	}

	err = lh.svc.UpdateLessonPreview(ctx, req.Preview, parsedLessonID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

func (lh *LessonHandler) DeleteLesson(ctx *gin.Context) {

	//var lesson *domain.Lessons

	lid := ctx.Param("lesson_id")
	parsedLessonID, err := uuid.Parse(lid)
	if err != nil {
		validationError(ctx, err)
		return
	}

	lesson := &domain.Lessons{
		ID: parsedLessonID,
	}

	err = lh.svc.DeleteLesson(ctx, lesson)

	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

type UpdateLessonOrderRequest struct {
	LessonIDs []uuid.UUID `json:"lesson_ids"`
}

func (lh *LessonHandler) ReorderLesson(ctx *gin.Context) {

	var req UpdateLessonOrderRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	err := lh.svc.UpdateLessonOrder(ctx, req.LessonIDs)
	if err != nil {
		handleError(ctx, err)
		return

	}

	handleSuccess(ctx, nil)

}
