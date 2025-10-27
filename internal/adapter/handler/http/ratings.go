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

type RatingRequest struct {
	ContentQuality     float64 `json:"content_quality,omitempty"`
	CourseDifficulty   float64 `json:"course_difficulty,omitempty"`
	PracticalValue     float64 `json:"practical_value,omitempty"`
	CourseOrganization float64 `json:"course_organization,omitempty"`
	ValueForMoney      float64 `json:"value_for_money,omitempty"`
	CourseComment      string  `json:"course_comment,omitempty"`
	TeachingQuality    float64 `json:"teaching_quality,omitempty"`
	Engagement         float64 `json:"engagement,omitempty"`
	Responsiveness     float64 `json:"responsiveness,omitempty"`
	Support            float64 `json:"support,omitempty"`
	Communication      float64 `json:"communication,omitempty"`
	InstructorComment  string  `json:"instructor_comment,omitempty"`
}

func (h *RatingHandler) RateCourseAndInstructor(ctx *gin.Context) {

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

	var req RatingRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
	}

	courseRating := &domain.CourseRatings{
		RatingToken:        parsedToken,
		ContentQuality:     req.ContentQuality,
		CourseDifficulty:   req.CourseDifficulty,
		PracticalValue:     req.PracticalValue,
		CourseOrganization: req.CourseOrganization,
		ValueForMoney:      req.ValueForMoney,
		CourseComment:      req.CourseComment,
	}
	instructorRating := &domain.InstructorRating{
		RatingToken:       parsedToken,
		TeachingQuality:   req.TeachingQuality,
		Engagement:        req.Engagement,
		Responsiveness:    req.Responsiveness,
		Support:           req.Support,
		Communication:     req.Communication,
		InstructorComment: req.InstructorComment,
	}
	ratingAgg := &domain.RatingAggregate{
		CourseRatings:    *courseRating,
		InstructorRating: *instructorRating,
	}

	err = h.Service.UpdateInstructorAndCourseRating(ctx, ratingAgg)
	if err != nil {
		handleError(ctx, err)
		return
	}
	h.JobService.CreateJob("process-update-course-rating", domain.JobPayload{})
	h.JobService.CreateJob("process-update-instructor-rating", domain.JobPayload{})

	handleSuccess(ctx, nil)
}
func (h *RatingHandler) GetCoursInfoFromRatingToken(ctx *gin.Context) {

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
	courseInfo, err := h.Service.GetCourseInfoFromCourseRatingToken(ctx, parsedToken)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, courseInfo)

}
