package http

import (
	"net/http"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ChapterHandler struct {
	svc port.ChapterService
}

func NewChapterHandler(service port.ChapterService) *ChapterHandler {
	return &ChapterHandler{svc: service}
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
			ctx.JSON(http.StatusBadRequest, gin.H{"error": errors})
			return
		}
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": errors})
		return
	}

	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		// Handle invalid UUID
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid UUID format",
		})
		return
	}

	chapter := &domain.Chapters{
		Title:       req.Title,
		Description: req.Description,
		Order:       req.Order,
		CourseID:    parsedID,
	}

	newChapter, err := h.svc.CreateChapter(ctx, chapter)
	if err != nil {
		if err == domain.ErrConflictingData {
			ctx.JSON(http.StatusConflict, gin.H{"error": "Chapter already exists. Please change the title of the chapter."})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error this": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{
		"chapter_id": newChapter.ID,
		"message":    "Chapter Created Successfully",
	})

}

type UpdateChapterRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (h *ChapterHandler) UpdateChapter(ctx *gin.Context) {
	var req UpdateChapterRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error()})
		return
	}
	cid := ctx.Param("chapter_id")
	parsedID, err := uuid.Parse(cid)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	chapter := &domain.Chapters{
		Title:       req.Title,
		Description: req.Description,
		ID:          parsedID,
	}

	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	tokenPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token payload"})
		return
	}

	userID := tokenPayload.UserId

	updatedChapter, err := h.svc.UpdateChapters(ctx, chapter, userID)

	if err != nil {
		ctx.JSON(500, gin.H{"error this": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{
		"chapter_id": updatedChapter.ID,
		"message":    "Update Successfully",
	})

}

func (h *ChapterHandler) DeleteChapter(ctx *gin.Context) {

	lid := ctx.Param("chapter_id")
	parsedChapterID, err := uuid.Parse(lid)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	chapter := &domain.Chapters{
		ID: parsedChapterID,
	}
	err = h.svc.DeleteChapter(ctx, chapter)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.svc.UpdateChapterOrder(ctx, req.ChapterIDs)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return

	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "chapter Reordered",
	})

}
