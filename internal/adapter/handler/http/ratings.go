package http

import (
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type RatingHandler struct {
	Service    port.RatingService
	JobService port.JobService
}

func NewRatingHandler(service port.RatingService, js port.JobService) *RatingHandler {
	return &RatingHandler{
		Service:    service,
		JobService: js}
}

type RateCourseRequest struct {
	Clarity       int     `json:"clarity_of_course"`
	TeachingStyle int     `json:"teaching_style"`
	Engagement    int     `json:"engagement"`
	Usefullness   int     `json:"usefullness"`
	ValueForMoney int     `json:"value_for_money"`
	Comment       *string `json:"comment"`
}

func (h *RatingHandler) RateCourse(ctx *gin.Context) {

	token := ctx.Query("token")

	if token == "" {
		validationError(ctx, domain.ErrEmptyToken)
		return
	}
	parsedToken, err := uuid.Parse(token)
	if err != nil {
		handleError(ctx, err)
		return
	}

	var req RateCourseRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
	}

	rating := &domain.Rating{
		RatingToken:   parsedToken,
		Clarity:       req.Clarity,
		TeachingStyle: req.TeachingStyle,
		Engagement:    req.Engagement,
		Usefulness:    req.Usefullness,
		ValueForMoney: req.ValueForMoney,
		Comment:       req.Comment,
	}
	courseId, err := h.Service.GetCourseIDFromRatingToken(ctx, parsedToken)
	if err != nil {

		handleError(ctx, err)
		return
	}
	job := domain.JobPayload{
		CourseID: courseId,
	}
	err = h.Service.UpdateRatings(ctx, rating)
	if err != nil {
		handleError(ctx, err)
		return
	}
	h.JobService.CreateJob("process-update-course-rating", domain.JobPayload{})

	h.JobService.CreateJob("process-update-course-rating", domain.JobPayload{})

	h.JobService.CreateJob("process-update-instructor-rating", job)

	handleSuccess(ctx, nil)
}
