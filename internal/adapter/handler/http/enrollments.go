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
	CourseId uuid.UUID `json:"course_id"`
}

func (h *EnrollmentHandler) Enroll(ctx *gin.Context) {
	var req InsertRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error 123": err.Error()})
		return
	}

	payload, exists := ctx.Get(authorizationPayloadKey)

	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error this": "Unauthorized"})
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization payload"})
		return
	}

	// Bind and validate the request

	enrollStudent := domain.Enrollments{
		CourseID: req.CourseId,
		UserID:   userPayload.UserId,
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

type CheckRequest struct {
	CourseId uuid.UUID `json:"course_id"`
}

func (h *EnrollmentHandler) CheckStudentForEnrollment(ctx *gin.Context) {
	var req CheckRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error this": "Unauthorized"})
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization payload"})
		return
	}

	// Bind and validate the request

	enrollStudent := domain.Enrollments{
		CourseID: req.CourseId,
	}

	err := h.svc.IsStudentEnrolled(ctx, userPayload.UserId, enrollStudent.CourseID)

	if err != nil {

		ctx.JSON(http.StatusUnauthorized, gin.H{"error this": "Unauthorized"})
		return

	}

	ctx.JSON(200, gin.H{

		"Message": " Student is enrolled",
	})

}
