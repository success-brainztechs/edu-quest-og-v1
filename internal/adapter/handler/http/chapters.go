package http

import (
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ChapterHandler struct {
	svc  port.ChapterService
	csvc port.CourseService
}

func NewChapterHandler(service port.ChapterService, courseService port.CourseService) *ChapterHandler {
	return &ChapterHandler{svc: service, csvc: courseService}
}

type NewChapterRequest struct {
	Title       string `json:"title" binding:"required,min=3"`
	Description string `json:"description" binding:"required,min=10"`
	Order       int    `json:"order"`
}

func (h *ChapterHandler) CreateChapter(ctx *gin.Context) {

	var req NewChapterRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}
		validationError(ctx, err)
		return
	}

	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}
	tokenPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		// Handle invalid UUID
		handleError(ctx, domain.ErrInvalidUUID)
		return
	}

	meta := extractMeta(ctx)
	meta.UserID = tokenPayload.UserId

	chapter := &domain.Chapters{
		CreatedBy:   tokenPayload.UserId,
		Title:       req.Title,
		Description: req.Description,
		Order:       req.Order,
		CourseID:    parsedID,
	}

	newChapter, err := h.svc.CreateChapter(ctx, chapter, &meta)
	if err != nil {
		handleError(ctx, err)
		return
	}
	rsp := newChapterResponse(newChapter)

	handleSuccess(ctx, rsp)

}

type UpdateChapterRequest struct {
	CourseID    uuid.UUID
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (h *ChapterHandler) UpdateChapter(ctx *gin.Context) {
	var req UpdateChapterRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}
	tokenPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}
	meta := extractMeta(ctx)
	id := ctx.Param("id")

	parsedCourseID, err := uuid.Parse(id)
	if err != nil {
		// Handle invalid UUID
		handleError(ctx, domain.ErrInvalidUUID)
		return
	}
	cid := ctx.Param("chapter_id")
	parsedID, err := uuid.Parse(cid)

	if err != nil {
		validationError(ctx, err)
		return
	}

	chapter := &domain.Chapters{
		CourseID:    parsedCourseID,
		Title:       req.Title,
		Description: req.Description,
		ID:          parsedID,
	}

	meta.UserID = tokenPayload.UserId

	updatedChapter, err := h.svc.UpdateChapters(ctx, chapter, &meta)

	if err != nil {
		handleError(ctx, err)
		return
	}
	rsp := updateChapterResponse(updatedChapter)

	handleSuccess(ctx, rsp)
}

func (h *ChapterHandler) DeleteChapter(ctx *gin.Context) {

	lid := ctx.Param("chapter_id")
	parsedChapterID, err := uuid.Parse(lid)
	if err != nil {
		validationError(ctx, err)
		return
	}

	cid := ctx.Param("id")
	parsedCourseId, err := uuid.Parse(cid)
	if err != nil {
		validationError(ctx, err)
		return
	}

	chapter := &domain.Chapters{
		ID: parsedChapterID,
	}

	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}
	tokenPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}
	meta := extractMeta(ctx)
	meta.UserID = tokenPayload.UserId
	err = h.svc.DeleteChapter(ctx, chapter, &meta)
	if err != nil {
		handleError(ctx, err)
		return
	}

	courseDuration, err := h.csvc.CalculateCourseDuration(ctx, parsedCourseId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	err = h.csvc.UpdateCourseDuration(ctx, courseDuration, parsedCourseId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(200, gin.H{"deleted_chapter": chapter.ID})
}

type UpdateChapterOrder struct {
	ChapterIDs []uuid.UUID `json:"chapter_ids"`
}

func (h *ChapterHandler) ReorderChapter(ctx *gin.Context) {

	var req UpdateChapterOrder

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	err := h.svc.UpdateChapterOrder(ctx, req.ChapterIDs)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)

}
