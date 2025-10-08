package http

import (
	"net/http"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
)

type ProfileProgressTrackingHandler struct {
	svc port.ProfileProgressTrackingService
}

func NewProfileProgressTrackinghandler(service port.ProfileProgressTrackingService) *ProfileProgressTrackingHandler {
	return &ProfileProgressTrackingHandler{svc: service}
}

// profileProgressData.Feature = "certifications"
// 	profileProgressData.Step = 2
// 	profileProgressData.ProfileId = *profile_id

type ProfileProgressTrackingRequest struct {
	Feature string `json:"feature"`
	Step    int    `json:"step"`
}

func (h *ProfileProgressTrackingHandler) TrackProfileProgressStep(ctx *gin.Context) {

	var req ProfileProgressTrackingRequest

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": errors})
			return
		}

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

	progress := domain.InstructorProfileProgress{
		Feature: req.Feature,
		Step:    req.Step,
	}

	_, err := h.svc.TrackInstructorProfileProgress(ctx, &progress, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}
