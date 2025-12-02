package http

import (
	"strconv"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type SessionHandler struct {
	Service     port.SessionService
	userService port.UserService
}

func NewSessionHandler(service port.SessionService, us port.UserService) *SessionHandler {
	return &SessionHandler{Service: service, userService: us}
}

func (h *SessionHandler) GetInstructorProfile(ctx *gin.Context) {
	// Get search query parameter
	search := ctx.Query("search")

	c, err := h.Service.GetInstructors(ctx, search)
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
func (h *SessionHandler) GetInstructorProfileCursor(ctx *gin.Context) {
	// Get query parameters
	search := ctx.Query("search")
	cursor := ctx.Query("cursor")
	limitStr := ctx.DefaultQuery("limit", "4")

	// Parse limit
	limit, err := strconv.ParseUint(limitStr, 10, 64)
	if err != nil || limit == 0 || limit > 100 {
		limit = 10 // Default limit
	}

	// Get instructors
	result, err := h.Service.GetInstructorsCursor(ctx, search, cursor, limit)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, result)
}

func (h *SessionHandler) GetInstructorProfileDetails(ctx *gin.Context) {

	id := ctx.Param("profile_id")
	parsedProfileID := uuid.MustParse(id)

	c, err := h.Service.GetInstructorProfileFromProfileID(ctx, parsedProfileID)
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
	OTP            string    `json:"otp"`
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
	err := h.userService.VerifyPhoneByOtpForSessionBooking(ctx, domain.OTP{PhoneNumber: req.PhoneNumber, Otp: req.OTP})
	if err != nil {
		handleError(ctx, err)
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
func (h *SessionHandler) GetAllSessionBookingList(ctx *gin.Context) {
	c, err := h.Service.GetAllSessionBookingList(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, c)

}

type UpdateBookingReqest struct {
	Status       string    `json:"status"`
	File         string    `json:"upload_url"`
	AdminRemarks string    `json:"admin_remarks"`
	UpdatedBy    uuid.UUID `json:"updated_by"`
}

func (h *SessionHandler) UpdateBookingList(ctx *gin.Context) {
	var req UpdateBookingReqest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	id := ctx.Param("booking_id")
	parsedID := uuid.MustParse(id)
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
		ID:            parsedID,
		BookingStatus: req.Status,
		UpdatedBy:     userPayload.UserId,
		ApprovedBy:    userPayload.UserId,
		UploadFile:    req.File,
	}
	err := h.Service.UpdateSessionBookings(ctx, &book)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)

}
func (h *SessionHandler) GetTutorBookings(ctx *gin.Context) {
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

	c, err := h.Service.GetTutorBookings(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, c)

}
func (h *SessionHandler) GetStudentBookings(ctx *gin.Context) {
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

	c, err := h.Service.GetStudentSessionBookings(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, c)

}
func (h *SessionHandler) MarkSessionComplete(ctx *gin.Context) {

	id := ctx.Param("booking_id")
	parsedID := uuid.MustParse(id)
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
		ID:        parsedID,
		UpdatedBy: userPayload.UserId,
	}
	err := h.Service.MarkAsComplete(ctx, &book)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)

}

type MeetLinkRequest struct {
	MeetLink string `json:"meet_link"`
}

func (h *SessionHandler) AddMeetLink(ctx *gin.Context) {

	var req MeetLinkRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)

	}

	id := ctx.Param("booking_id")
	parsedID := uuid.MustParse(id)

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
		ID:        parsedID,
		UpdatedBy: userPayload.UserId,
		MeetLink:  req.MeetLink,
	}
	err := h.Service.AddMeetLink(ctx, &book)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)

}
func (h *SessionHandler) GetTutorStats(ctx *gin.Context) {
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

	stats, err := h.Service.GetTutorStats(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, stats)

}

func (h *SessionHandler) GetBookingsSummary(ctx *gin.Context) {

	stats, err := h.Service.GetSessionSummary(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, stats)

}
func (h *SessionHandler) GetSessionStats(ctx *gin.Context) {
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

	stats, err := h.Service.GetSessionStats(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, NewSessionStatsResponse(stats))
}
