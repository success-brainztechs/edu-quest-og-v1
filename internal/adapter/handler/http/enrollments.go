package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type EnrollmentHandler struct {
	svc port.EnrollmentService
}

func NewEnrollmentHandler(service port.EnrollmentService) *EnrollmentHandler {
	return &EnrollmentHandler{svc: service}
}

type InsertRequest struct {
	UserID   uuid.UUID `json:"user_id"`
	CourseId uuid.UUID `json:"course_id"`
}

func (h *EnrollmentHandler) Enroll(ctx *gin.Context) {

	var req InsertRequest

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	enrollStudent := domain.Enrollments{
		CourseID: req.CourseId,
		UserID:   req.UserID,
	}

	estudent, err := h.svc.Enroll(ctx, &enrollStudent)

	if err != nil {

		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{
		"id":      estudent.ID,
		"Message": "enrolled successfully",
	})

}
