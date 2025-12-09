package http

import (
	"fmt"
	"strconv"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type EnrollmentHandler struct {
	svc port.EnrollmentService
}

func NewEnrollmentHandler(service port.EnrollmentService) *EnrollmentHandler {
	return &EnrollmentHandler{svc: service}
}

type EnrollStudentRequest struct {
	CourseId      *string `json:"course_id,omitempty"`
	CourseType    string  `json:"course_type"`
	TransactionId *string `json:"transaction_id,omitempty"`
	PaymentStatus *string `json:"payment_status,omitempty"`
}

func (h *EnrollmentHandler) Enroll(ctx *gin.Context) {
	var req EnrollStudentRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	payload, exists := ctx.Get(authorizationPayloadKey)

	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	enrollStudent := &domain.Enrollments{
		CourseType:    req.CourseType,
		PaymentStatus: req.PaymentStatus,
		UserID:        userPayload.UserId,
	}

	if req.CourseId != nil && req.CourseType == "paid" {
		handleError(ctx, fmt.Errorf("you cannot enroll directly in paid course"))
		return
	}

	if req.TransactionId != nil {
		parsedTransactionId, err := uuid.Parse(*req.TransactionId)
		if err != nil {
			handleError(ctx, err)
			return
		}
		enrollStudent.TransactionId = parsedTransactionId
	} else {
		enrollStudent.TransactionId = uuid.Nil
	}

	if req.CourseId != nil {
		parsedCourseId, err := uuid.Parse(*req.CourseId)
		if err != nil {
			handleError(ctx, err)
			return
		}
		enrollStudent.CourseID = parsedCourseId
	} else {
		enrollStudent.CourseID = uuid.Nil
	}

	estudent, CourseTrack, err := h.svc.Enroll(ctx, enrollStudent)

	if err != nil {
		handleError(ctx, err)
		return
	}

	//
	resp := enrollCourseResponse(estudent, CourseTrack)
	handleSuccess(ctx, resp)

}

type CheckRequest struct {
	CourseId uuid.UUID `json:"course_id"`
}

func (h *EnrollmentHandler) CheckStudentForEnrollment(ctx *gin.Context) {
	var req CheckRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	enrollStudent := domain.Enrollments{
		CourseID: req.CourseId,
	}

	err := h.svc.IsStudentEnrolled(ctx, userPayload.UserId, enrollStudent.CourseID)

	if err != nil {
		handleError(ctx, err)
		return

	}

	handleSuccess(ctx, nil)

}

func (h *EnrollmentHandler) GetAllCourseListofEnrolledStudent(ctx *gin.Context) {

	page_no := ctx.Query("page")
	parsedpage, _ := strconv.ParseUint(page_no, 0, 64)

	size := ctx.Query("size")
	parsedsize, _ := strconv.ParseUint(size, 0, 64)

	completed := ctx.Query("completed")

	active := ctx.Query("active")

	payload, exists := ctx.Get(authorizationPayloadKey)

	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	if active == "true" && completed == "true" {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	filter := ""
	if active == "true" {
		filter = "active"
	} else if completed == "true" {
		filter = "completed"
	}
	courses, total_count, err := h.svc.GetAllCourseListforEnrolledStudent(ctx, userPayload.UserId, parsedpage, parsedsize, filter)

	if err != nil {
		handleError(ctx, err)
		return
	}
	response := make([]gin.H, 0)
	for _, c := range courses {
		response = append(response, gin.H{
			"id":                c.ID,
			"course_title":      c.CourseTitle,
			"instructor":        c.Profile,
			"price":             c.Price,
			"rating":            c.Rating,
			"cover_image":       c.CoverImage,
			"category":          c.Category,
			"lessons_completed": c.CompletedLesson,
			"lesson_count":      c.TotalLesson,
			"progress":          c.ProgressPercent,
			"enrolled_date":     c.CreatedAt,
			"is_completed":      c.IsComplted,
			"time_left":         c.TimeLeft,
		})
	}

	pagiationData := NewPaginatedData(response, parsedpage, parsedsize, total_count)

	handleSuccess(ctx, pagiationData)

}

func (h *EnrollmentHandler) GetCourseCountOfEnrolledStudent(ctx *gin.Context) {
	payload, exists := ctx.Get(authorizationPayloadKey)

	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	count, err := h.svc.GetCountOfEnrolledActiveCompletedCourse(ctx, userPayload.UserId)

	if err != nil {
		handleError(ctx, err)
		return
	}
	response := courseCountResponse(count)
	handleSuccess(ctx, response)

}
