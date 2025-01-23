package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type ChapterHandler struct {
	svc port.ChapterService
}

func NewChapterHandler(service port.ChapterService) *ChapterHandler {
	return &ChapterHandler{svc: service}
}

type NewChapterRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Order       int    `json:"order"`
}

func (h *ChapterHandler) CreateChapter(ctx *gin.Context) {

	var req NewChapterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error()})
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
		Title:      req.Title,
		Descrption: req.Description,
		Order:      req.Order,
		CourseID:   parsedID,
	}

	newChapter, err := h.svc.CreateChapter(ctx, chapter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error this": err.Error()})
		return
	}
	ctx.JSON(200, gin.H{
		"chapter_id": newChapter.ID,
		"message":    "Chapter Created Successfully",
	})

}
