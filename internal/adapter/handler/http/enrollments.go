package http

import (
	"net/http"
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
	CourseId uuid.UUID `json:"course_id"`
}

func (h *EnrollmentHandler) Enroll(ctx *gin.Context) {
	var req EnrollStudentRequest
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
	courseTracking := domain.User_Course_Progress{
		CourseID: req.CourseId,
		UserId:   userPayload.UserId,
	}
	enrollStudent := domain.Enrollments{
		CourseID: req.CourseId,
		UserID:   userPayload.UserId,
	}

	estudent, CourseTrack, err := h.svc.Enroll(ctx, &enrollStudent, &courseTracking)

	if err != nil {

		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{
		"enrollement_id":    estudent.ID,
		"courseTracking_id": CourseTrack.Id,
		"message":           "enrolled successfully",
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

		ctx.JSON(http.StatusUnauthorized, gin.H{"Error": err.Error()})

		return

	}

	ctx.JSON(200, gin.H{

		"Message": " Student is enrolled",
	})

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
		ctx.JSON(http.StatusUnauthorized, gin.H{"error this": "Unauthorized"})
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization payload"})
		return
	}

	if active == "true" && completed == "true" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Cannot filter by both active and completed courses."})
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
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	response := make([]gin.H, 0)
	for _, c := range courses {
		response = append(response, gin.H{

			"course_id":       c.ID,
			"title":           c.CourseTitle,
			"instructor_name": c.Profile,
			"price":           c.Price,
			"rating":          c.Rating,
			"image":           c.CoverImage,
			"category":        c.Category,
			"progressPercent": c.ProgressPercent,
		})
	}

	ctx.JSON(200, gin.H{
		"data":        response,
		"size":        size,
		"page":        page_no,
		"total_count": total_count,
	})

}

func (h *EnrollmentHandler) GetCourseCountOfEnrolledStudent(ctx *gin.Context) {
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

	count, err := h.svc.GetCountOfEnrolledActiveCompletedCourse(ctx, userPayload.UserId)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{

		"enrolled_course":  count.EnrolledCourse,
		"active_course":    count.ActiveCourse,
		"completed_course": count.CompletedCourse,
	})

}
