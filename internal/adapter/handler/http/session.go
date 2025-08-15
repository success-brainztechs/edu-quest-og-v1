package http

import (
	"github.com/brainztechs/edu-quest/internal/core/domain"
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
	var list []instructorProfileData
	for i := range c {

		resp := InstructorProfileResponse(c[i])
		list = append(list, resp)

	}
	handleSuccess(ctx, list)

}

func (h *SessionHandler) GetInstructorProfileDetails(ctx *gin.Context) {

	id := ctx.Param("profile_id")
	parsedProfileID := uuid.MustParse(id)

	c, err := h.Service.GetInstructorProfile(ctx, parsedProfileID)
	if err != nil {
		handleError(ctx, err)
		return
	}
	resp := instructorProfileDetailsResponse(c)
	handleSuccess(ctx, resp)

}

type BookingRequest struct {
	TutorID        uuid.UUID `json:"tutor_id"`
	SessionType    string    `json:"session_type"`
	BookedDate     string    `json:"booked_date"`
	BookedTimes    []string  `json:"booked_times"`
	SpecialRequest string    `json:"special_request"`
	PhoneNumber    string    `json:"phone_number"`
}

func (h *SessionHandler) CreateSessionBooking(ctx *gin.Context) {
	var req BookingRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)

	}
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}

	book := domain.Bookings{
		StudentID:      userPayload.UserId,
		TutorID:        req.TutorID,
		SessionType:    req.SessionType,
		BookedDate:     req.BookedDate,
		BookedTimes:    req.BookedTimes,
		SpecialRequest: req.SpecialRequest,
		PhoneNumber:    req.PhoneNumber,
	}

	b, err := h.Service.CreateSessionBooking(ctx, &book)
	if err != nil {
		handleError(ctx, err)
		return
	}
	resp := newSessionBookingResponse(b)
	handleSuccess(ctx, resp)

}
