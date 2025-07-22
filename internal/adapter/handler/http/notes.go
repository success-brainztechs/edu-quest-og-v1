package http

import (
	"net/http"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type NotesHandler struct {
	svc port.NoteService
}

func NewNotesHandler(service port.NoteService) *NotesHandler {
	return &NotesHandler{svc: service}
}

type InsertNotesRequest struct {
	UserId   uuid.UUID `json:"user_id"`
	LessonID uuid.UUID `json:"lesson_id"`
	Notes    string    `json:"notes"`
}

func (h *NotesHandler) CreateNotes(ctx *gin.Context) {

	var req InsertNotesRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}
	tokenPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}

	id := ctx.Param("lesson_id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}
	notes := domain.UserLessonNotes{
		UserID:   tokenPayload.UserId,
		LessonID: parsedID,
		Notes:    req.Notes,
	}
	err = h.svc.InsertNotes(ctx, &notes)
	if err != nil {
		handleError(ctx, err)
		return
	}
	ctx.JSON(201, gin.H{
		"message": "Notes Created",
	})

}
func (h *NotesHandler) GetNotes(ctx *gin.Context) {

	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}
	tokenPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}

	id := ctx.Param("lesson_id")

	parsedID, err := uuid.Parse(id)
	if err != nil {

		validationError(ctx, domain.ErrInvalidUUID)
		return

	}

	notes, err := h.svc.GetNotesByLessonIDAndUserID(ctx, tokenPayload.UserId, parsedID)

	if err != nil {
		handleError(ctx, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"notes": notes,
	})

}

func (h *NotesHandler) UpdateNotes(ctx *gin.Context) {

	var req InsertNotesRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error()})
		return
	}
	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}
	tokenPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}

	id := ctx.Param("lesson_id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		// Handle invalid UUID
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}
	notes := domain.UserLessonNotes{
		UserID:   tokenPayload.UserId,
		LessonID: parsedID,
		Notes:    req.Notes,
	}
	err = h.svc.UpdateNotes(ctx, &notes)
	if err != nil {
		validationError(ctx, err)
		return
	}
	ctx.JSON(200, gin.H{
		"message": "Notes Updated",
	})

}
