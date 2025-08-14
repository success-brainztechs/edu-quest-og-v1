package http

import (
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SessionHandler struct {
	Service port.SessionService
}

func NewSessionHandler(service port.SessionService) *SessionHandler {
	return &SessionHandler{Service: service}
}

func (h *SessionHandler) GetInstructorProfile(ctx *gin.Context) {

	c, err := h.Service.GetInstructors(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, c)
}
func (h *SessionHandler) GetInstructorProfilebyProfileID(ctx *gin.Context) {

	id := ctx.Param("profile_id")
	parsedProfileID := uuid.MustParse(id)

	c, err := h.Service.GetInstructorsBYProfileID(ctx, parsedProfileID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, c)
}
