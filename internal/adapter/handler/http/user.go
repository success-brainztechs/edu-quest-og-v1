// handler/user_handler.go
package http

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/brainztechs/edu-quest/internal/core/constants"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/brainztechs/edu-quest/internal/core/util"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	auth_svc       port.AuthService
	svc            port.UserService
	awsService     port.AwsService
	notification   port.NotificationService
	paymentService port.PaymentService
	sessionService port.SessionService
	courseService  port.CourseService
}

func NewUserHandler(service port.UserService, auth_service port.AuthService, awsService port.AwsService, notifSer port.NotificationService, paymentService port.PaymentService, sessionSvc port.SessionService, courseSvc port.CourseService) *UserHandler {
	return &UserHandler{
		svc:            service,
		auth_svc:       auth_service,
		awsService:     awsService,
		notification:   notifSer,
		paymentService: paymentService,
		sessionService: sessionSvc,
		courseService:  courseSvc,
	}
}

type RegisterRequest struct {
	FirstName   string `json:"firstname" binding:"required,alpha"`
	LastName    string `json:"lastname" binding:"required,alpha"`
	MiddleName  string `json:"middlename"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=8"`
	RoleType    string `json:"roletype" binding:"required"`
}

func (h *UserHandler) RegisterUser(ctx *gin.Context) {
	var req RegisterRequest

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {

		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {

			handleError(ctx, err)
			return
		}

		handleError(ctx, err)
	}

	user := domain.User{
		UserName: strings.ToLower(req.Email),
		Password: strings.TrimSpace(req.Password),
	}

	trimmedLowerCaseEmail := strings.ToLower(strings.TrimSpace(req.Email))

	userAggregate := domain.UserAggregate{
		User:     user,
		RoleType: req.RoleType,
		Profile: &domain.Profile{
			FirstName:   req.FirstName,
			MiddleName:  req.MiddleName,
			LastName:    req.LastName,
			Email:       trimmedLowerCaseEmail,
			PhoneNumber: req.PhoneNumber,
		},
	}

	// Call the service layer
	_, err := h.svc.Register(ctx, &userAggregate)

	if err != nil {
		handleError(ctx, err)
		return
	}

	rsp := newUserResponse(&userAggregate)

	// Respond with the result
	handleSuccess(ctx, rsp)
}

func (h *UserHandler) RequestVerifyEmail(ctx *gin.Context) {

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

	err := h.svc.VerifyYourEmail(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

func (h *UserHandler) VerifyProfile(ctx *gin.Context) {

	token := ctx.Query("token")

	if token == "" {
		validationError(ctx, domain.ErrEmptyToken)
		return
	}
	err := h.svc.VerifyEmailByToken(ctx, token)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

func (h *UserHandler) SendOTPForPhoneVerification(ctx *gin.Context) {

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
	otp, err := h.svc.CreateOtpForPhone(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, otp)
}

type OtpRequest struct {
	PhoneNumber string `json:"phone_number"`
}

func (h *UserHandler) SendOTPPhoneForSessionBooking(ctx *gin.Context) {
	var req OtpRequest

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {

		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {

			handleError(ctx, err)
			return
		}

		handleError(ctx, err)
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
	otp, err := h.svc.CreateOtpForPhoneSessionBooking(ctx,
		domain.PhoneOtp{PhoneNumber: req.PhoneNumber,
			UserID: userPayload.UserId})
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, otp)
}
func (h *UserHandler) GetNotifications(ctx *gin.Context) {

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
	notification, err := h.notification.GetNotificationForUser(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}
	resp := newNotificationResponse(notification)
	handleSuccess(ctx, resp)
}
func (h *UserHandler) GetNotificationsForAdmin(ctx *gin.Context) {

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
	if userPayload.RoleName == "ROLE_ADMIN" {
		notification, err := h.notification.GetNotificationsForAdmin(ctx)
		if err != nil {
			handleError(ctx, err)
			return
		}
		resp := newNotificationResponse(notification)
		handleSuccess(ctx, resp)
		return

	}
	handleError(ctx, domain.ErrUnauthorized)

}
func (h *UserHandler) MarkAsRead(ctx *gin.Context) {

	id := ctx.Param("id")
	parsedID, err := uuid.Parse(id)
	if err != nil {
		// Handle invalid UUID
		handleError(ctx, domain.ErrInvalidUUID)
		return
	}

	err = h.notification.MarkAsRead(ctx, parsedID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}
func (h *UserHandler) DeleteNotification(ctx *gin.Context) {

	id := ctx.Param("id")
	parsedID, err := uuid.Parse(id)
	if err != nil {
		handleError(ctx, domain.ErrInvalidUUID)
		return
	}

	err = h.notification.DeleteNotificationById(ctx, parsedID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

func (h *UserHandler) MarkAllAsRead(ctx *gin.Context) {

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

	err := h.notification.MarkAllNotificationAsRead(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

type PhoneVerificationRequest struct {
	OTP string `json:"otp"`
}

func (h *UserHandler) VerifyPhone(ctx *gin.Context) {
	var req PhoneVerificationRequest

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	err := h.svc.VerifyPhoneByOtp(ctx, req.OTP)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

type PhoneVerificationRequestForSession struct {
	OTP         string `json:"otp"`
	PhoneNumber string `json:"phone_number"`
}

func (h *UserHandler) VerifyPhoneByOtpForSessionBooking(ctx *gin.Context) {
	var req PhoneVerificationRequestForSession

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	err := h.svc.VerifyPhoneByOtpForSessionBooking(ctx, domain.OTP{PhoneNumber: req.PhoneNumber, Otp: req.OTP})
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

type InstructorBioRequest struct {
	ProfilePhotoUrl   string   `json:"profile_photo_url,omitempty"`
	Bio               string   `json:"bio" binding:"required,min=3"`
	Country           string   `json:"country" binding:"required"`
	DateOfBirth       string   `json:"date_of_birth" binding:"required"`
	Languages         []string `json:"languages"`
	Categories        []string `json:"categories"`
	YearsOfExperience string   `json:"years_of_experience" binding:"required"`
	EmploymentStatus  string   `json:"employment_status" binding:"required"`
	LinkedUrl         string   `json:"linkedin_url,omitempty"`
	AudienceLevels    []string `json:"audience_levels"`
	TeachingMethods   []string `json:"teaching_methods"`
	DeletedLanguages  []string `json:"deleted_languages"`
	DeletedCategories []string `json:"deleted_categories"`
}

func (h *UserHandler) InsertInstructorBio(ctx *gin.Context) {
	var req InstructorBioRequest

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			handleError(ctx, err)
			return
		}

		handleError(ctx, err)
		return
	}
	// Check the array types

	if len(req.Languages) == 0 || len(req.Categories) == 0 || req.Categories == nil || len(req.AudienceLevels) == 0 || len(req.TeachingMethods) == 0 {
		validationError(ctx, domain.ErrMissingField)
		return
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
	instructor := domain.InstructorBioAggregate{
		Bio:               req.Bio,
		Country:           req.Country,
		DateOfBirth:       req.DateOfBirth,
		Languages:         req.Languages,
		Categories:        req.Categories,
		YearsOfExperience: req.YearsOfExperience,
		EmploymentStatus:  req.EmploymentStatus,
		LinkedUrl:         req.LinkedUrl,
		AudienceLevels:    req.AudienceLevels,
		ProfilePhotoUrl:   req.ProfilePhotoUrl,
		TeachingMethods:   req.TeachingMethods,
		DeletedCategories: req.DeletedCategories,
		DeletedLanguages:  req.DeletedLanguages,
	}

	_, err := h.svc.InsertInstructorBio(ctx, &instructor, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, instructor)

}

func (h *UserHandler) InsertInstructorCertifications(ctx *gin.Context) {
	var req domain.InstructorCertificationUpdate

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

	var deletedCertificateIds []uuid.UUID
	for _, certId := range req.DeletedCertificateIds {
		parsedId, err := uuid.Parse(certId)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err})
			return
		}

		deletedCertificateIds = append(deletedCertificateIds, parsedId)
	}

	_, err := h.svc.InsertInstructorCertifications(ctx, req.Certifications, userPayload.UserId, deletedCertificateIds)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, req.Certifications)
}

func (h *UserHandler) InsertInstructorEducations(ctx *gin.Context) {
	var req domain.InstructorEducationUpdate

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			handleError(ctx, err)
			return
		}

		handleError(ctx, err)
		return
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

	var DeletedEducationIds []uuid.UUID
	for _, eduId := range req.DeletedEducationIds {
		parsedId, err := uuid.Parse(eduId)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err})
			return
		}

		DeletedEducationIds = append(DeletedEducationIds, parsedId)
	}

	_, err := h.svc.InsertInstructorEducations(ctx, req.Educations, userPayload.UserId, DeletedEducationIds)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, req.Educations)
}

type PricingRequest struct {
	HourlyBaseRate       float64 `json:"hourly_base_rate" binding:"required"`
	TrialClassRate       float64 `json:"trial_class_rate,omitempty"`
	MultiSessionDiscount float64 `json:"multi_session_discount,omitempty"`
}

func (h *UserHandler) InsertInstructorPricing(ctx *gin.Context) {
	var req PricingRequest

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

	pricing := domain.Pricing{
		HourlyBaseRate:       req.HourlyBaseRate,
		TrialClassRate:       req.TrialClassRate,
		MultiSessionDiscount: req.MultiSessionDiscount,
	}

	_, err := h.svc.InsertInstructorPricing(ctx, &pricing, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, pricing)
}

type PricingResponse struct {
	HourlyBaseRate       float64 `json:"hourly_base_rate" binding:"required"`
	TrialClassRate       float64 `json:"trial_class_rate,omitempty"`
	MultiSessionDiscount float64 `json:"multi_session_discount,omitempty"`
}

func (h *UserHandler) GetInstructorPricing(ctx *gin.Context) {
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

	pricing, err := h.svc.GetInstructorPricing(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	pricingRespnose := PricingResponse{
		HourlyBaseRate:       pricing.HourlyBaseRate,
		TrialClassRate:       pricing.TrialClassRate,
		MultiSessionDiscount: pricing.MultiSessionDiscount,
	}

	handleSuccess(ctx, pricingRespnose)
}

type IntroductionVideoRequest struct {
	VideoUrl string `json:"video_url"`
	UploadId string `json:"upload_id"`
}

func (h *UserHandler) InsertInstructorVideoUrl(ctx *gin.Context) {
	var req IntroductionVideoRequest

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}

		validationError(ctx, err)
		return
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

	video_url, err := h.svc.InsertInstructorVideoUrl(ctx, req.VideoUrl, req.UploadId, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, video_url)
}

type AvailableTime struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type DayAvailability struct {
	Day           string          `json:"type"`
	AvailableTime []AvailableTime `json:"available_time"`
}

type InsertAvailabilityRequest struct {
	Timezone     string            `json:"timezone"`
	Availability []DayAvailability `json:"availability"`
	RemovedDays  []string          `json:"removed_days,omitempty"`
}

func (h *UserHandler) InsertInstructorAvailability(ctx *gin.Context) {
	var req InsertAvailabilityRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)
		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}
		validationError(ctx, err)
		return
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

	var result []domain.InstructorAvailability

	for _, dayAvail := range req.Availability {

		day := normalizeDay(dayAvail.Day)

		if !validateDay(day) {
			validationError(ctx, domain.ErrDayRequest)
			return
		}

		var times []domain.AvailableTime
		for _, t := range dayAvail.AvailableTime {
			times = append(times, domain.AvailableTime{
				From: t.From,
				To:   t.To,
			})
		}

		avail := domain.InstructorAvailability{
			Timezone:     req.Timezone,
			Day:          dayAvail.Day,
			Availability: times,
		}

		result = append(result, avail)
	}

	data, err := h.svc.InsertInstructorAvailability(ctx, result, userPayload.UserId, req.RemovedDays)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, data)
}
func (h *UserHandler) GetInstructorAvailability(ctx *gin.Context) {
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
	avail, err := h.svc.GetInstructorAvailability(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	// Convert each service model to response model
	var responseData []InstructorAvailabilityDetails
	for _, s := range avail {
		resp := util.Convert[domain.InstructorAvaiabilityWithProfileID, InstructorAvailabilityDetails](s)
		responseData = append(responseData, *resp)
	}

	// Send final structured response
	handleSuccess(ctx, responseData)
}

func (h *UserHandler) UpdateInstructorAvailability(ctx *gin.Context) {
	var req InsertAvailabilityRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)
		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}
		validationError(ctx, err)
		return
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

	for _, dayAvail := range req.Availability {
		var times []domain.AvailableTime
		for _, t := range dayAvail.AvailableTime {
			times = append(times, domain.AvailableTime{
				From: t.From,
				To:   t.To,
			})
		}

		avail := domain.InstructorAvailability{
			Timezone:     req.Timezone,
			Day:          dayAvail.Day,
			Availability: times,
		}
		AvailWithProfileID := domain.InstructorAvaiabilityWithProfileID{
			InstructorAvailability: avail,
			TutorID:                userPayload.UserId,
		}

		availability, err := h.svc.UpdateInstructorAvailability(ctx, &AvailWithProfileID)
		if err != nil {
			handleError(ctx, err)
			return
		}
		handleSuccess(ctx, availability)

	}

}

func (h *UserHandler) DeleteInstructorAvailability(ctx *gin.Context) {
	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}
	err = h.svc.DeleteInstructorAvailability(ctx, parsedID)
	if err != nil {
		handleError(ctx, err)
		return

	}
	handleSuccess(ctx, nil)

}

func (h *UserHandler) GetCompleteInstructorProfile(ctx *gin.Context) {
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

	complete_profile, err := h.svc.GetCompleteInstructorProfile(ctx, userPayload.UserId)

	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, complete_profile)
}

func (h *UserHandler) UpdateBasicInstructorInfo(ctx *gin.Context) {
	var req domain.InstructorBasicInfo
	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}

		validationError(ctx, err)
		return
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

	err := h.svc.UpdateBasicInstructorInfo(ctx, userPayload.UserId, &req)

	if err != nil {
		validationError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

func (h *UserHandler) UpdateInstructorAboutsAndSkills(ctx *gin.Context) {
	var req domain.InstructorAboutUpdate
	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}

		validationError(ctx, err)
		return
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

	err := h.svc.UpdateInstructorAboutsAndSkills(ctx, userPayload.UserId, &req)

	if err != nil {
		validationError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

func (h *UserHandler) UpdateInstructorCertificates(ctx *gin.Context) {
	var req domain.InstructorCertificationUpdate
	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}

		validationError(ctx, err)
		return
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

	err := h.svc.UpdateInstructorCertificate(ctx, userPayload.UserId, &req)

	if err != nil {
		validationError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

func (h *UserHandler) UpdateInstructorEducations(ctx *gin.Context) {
	var req domain.InstructorEducationUpdate
	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}

		validationError(ctx, err)
		return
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

	err := h.svc.UpdateInstructorEducation(ctx, userPayload.UserId, &req)

	if err != nil {
		validationError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

type SaveAllProfileRequest struct {
	BasicInfo      domain.InstructorBasicInfo           `json:"basic_info"`
	Abouts         domain.InstructorAboutUpdate         `json:"abouts"`
	Certifications domain.InstructorCertificationUpdate `json:"certifications"`
	Educations     domain.InstructorEducationUpdate     `json:"educations"`
}

func (h *UserHandler) UpdateCompleteInstructorProfile(ctx *gin.Context) {
	var req SaveAllProfileRequest
	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}

		validationError(ctx, err)
		return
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

	//Map to domain
	CompleteProfileData := &domain.CompleteInstructorProfileUpdate{
		BasicInfo:      req.BasicInfo,
		Abouts:         req.Abouts,
		Certifications: req.Certifications,
		Educations:     req.Educations,
	}

	err := h.svc.UpdateCompleteInstructorProfile(ctx, userPayload.UserId, CompleteProfileData)

	if err != nil {
		validationError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

type ProfileProgressResponse struct {
	Id      uuid.UUID `json:"id"`
	Feature string    `json:"feature"`
	Step    int       `json:"step"`
}

func (h *UserHandler) GetInstructorProfileProgress(ctx *gin.Context) {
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

	profileProgress, err := h.svc.GetInstructorProfileProgress(ctx, userPayload.UserId)
	if err != nil {
		validationError(ctx, err)
		return
	}

	if profileProgress == nil {
		handleSuccess(ctx, false)
		return
	}

	var resp ProfileProgressResponse

	resp.Id = profileProgress.Id
	resp.Feature = profileProgress.Feature
	resp.Step = profileProgress.Step

	handleSuccess(ctx, resp)
}

func (h *UserHandler) GetProfile(ctx *gin.Context) {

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

	profile, err := h.svc.GetProfile(ctx, &userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}
	if profile.RoleType == "ROLE_STUDENT" {
		rsp := getDetailsResponseForStudent(profile)
		handleSuccess(ctx, rsp)
		return

	} else {
		rsp := getDetailsResponseForInstructor(profile)
		handleSuccess(ctx, rsp)
	}

}

func (h *UserHandler) GetInstructorStats(ctx *gin.Context) {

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

	stats, err := h.svc.GetInstructorStats(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, stats)
}

type updateUserRequest struct {
	FirstName   string `json:"first_name" binding:"min=2"`
	MiddleName  string `json:"mid_name"`
	LastName    string `json:"last_name" binding:"min=2"`
	Phonenumber string `json:"phone" binding:"len=10,numeric"`
	ProfilePic  string `json:"profile_pic"`
	Bio         string `json:"bio"`
	Country     string `json:"country"`
	Address     string `json:"address"`
	LinkedIn    string `json:"linkedin"`
	Website     string `json:"website"`
}

func (h *UserHandler) UpdateProfile(ctx *gin.Context) {
	var req updateUserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"success":  false,
				"messages": errors,
			})
			return
		}

		validationError(ctx, err)
		return
	}

	if strings.Contains(req.FirstName, " ") ||
		strings.Contains(req.LastName, " ") {
		validationError(ctx, domain.ErrInvalidName)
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

	p1 := domain.Profile{
		FirstName:   req.FirstName,
		MiddleName:  req.MiddleName,
		LastName:    req.LastName,
		PhoneNumber: req.Phonenumber,
		ProfilePic:  req.ProfilePic,
		Bio:         req.Bio,
		Country:     req.Country,
		Address:     req.Address,
		LinkedIn:    req.Address,
		Website:     req.Website,
		UserID:      userPayload.UserId,
	}

	if err := h.svc.UpdateProfile(ctx, &p1); err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassWord string `json:"new_password" binding:"required,min=8"`
}

func (h *UserHandler) UpdatePassword(ctx *gin.Context) {
	var req UpdatePasswordRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			validationError(ctx, err)
			return
		}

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

	err := h.svc.UpdatePassword(ctx, req.OldPassword, req.NewPassWord, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)

}
func (h *UserHandler) DeleteUser(ctx *gin.Context) {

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

	err := h.svc.DeleteUser(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return

	}
	handleSuccess(ctx, nil)

}
func (h *UserHandler) GetAllUsers(ctx *gin.Context) {
	pageParam := ctx.DefaultQuery("page", "1")
	sizeParam := ctx.DefaultQuery("size", "10")
	searchTerm := ctx.DefaultQuery("searchTerm", "")
	roleType := ctx.DefaultQuery("role_type", "")
	page, err := strconv.ParseUint(pageParam, 10, 64)
	if err != nil || page == 0 {
		page = 1
	}

	size, err := strconv.ParseUint(sizeParam, 10, 64)
	if err != nil || size == 0 {
		size = 3
	}
	users, total, err := h.svc.GetAllUsers(ctx, page, size, searchTerm, roleType)
	if err != nil {
		handleError(ctx, err)
		return
	}

	data := NewPaginatedUsersResponse(users, page, total, size)

	ctx.JSON(http.StatusOK, data)
}
func (h *UserHandler) GetAllUsersFromID(ctx *gin.Context) {
	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}

	users, err := h.svc.GetUsersDetailsFromID(ctx, parsedID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, users)
}
func (h *UserHandler) GetUserStatsForAdmin(ctx *gin.Context) {

	stats, err := h.svc.GetUserStatsForAdmin(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, stats)
}
func (h *UserHandler) GetInstructorListForAdmin(ctx *gin.Context) {

	list, err := h.svc.GetInstructorListForAdmin(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, list)
}
func (h *UserHandler) GetInstructorsListForAdmin(ctx *gin.Context) {
	pageParam := ctx.DefaultQuery("page", "1")
	sizeParam := ctx.DefaultQuery("size", "10")
	searchTerm := ctx.DefaultQuery("search", "")

	page, err := strconv.ParseUint(pageParam, 10, 64)
	if err != nil || page == 0 {
		page = 1
	}
	size, err := strconv.ParseUint(sizeParam, 10, 64)
	if err != nil || size == 0 {
		size = 10
	}

	instructors, total, err := h.svc.GetInstructorsForAdminPaginated(ctx, searchTerm, page, size)
	if err != nil {
		handleError(ctx, err)
		return
	}

	resp := NewPaginatedAdminInstructorListResponse(instructors, page, size, total)
	ctx.JSON(http.StatusOK, resp)
}

func (h *UserHandler) GetStudentListForInstructor(ctx *gin.Context) {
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

	list, err := h.svc.GetStudentListForInstructor(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, list)
}

func (h *UserHandler) GetStudentsGroupedInCourses(ctx *gin.Context) {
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

	list, err := h.svc.GetStudentsGroupedInCourses(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, list)
}

func (h *UserHandler) GetInstructorDetailsForAdmin(ctx *gin.Context) {

	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}
	complete_profile, err := h.svc.GetInstructorDetailsByAdminFromProfileId(ctx, parsedID)

	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, complete_profile)
}

func (h *UserHandler) VerifyInstructor(ctx *gin.Context) {

	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}
	err = h.svc.UpdateInstructorStatus(ctx, parsedID)

	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}
func (h *UserHandler) GetCountsForAdmin(ctx *gin.Context) {

	c, err := h.svc.GetCountOfUnverifiedInstructorProfileAndUnverifiedCourses(ctx)

	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, c)
}

type InstructorEmailVerification struct {
	ProfileID uuid.UUID `json:"profile_id"`
}

func (h *UserHandler) RequestToVerifyEmail(ctx *gin.Context) {

	var req InstructorEmailVerification

	// Bind and validate the request
	err := ctx.ShouldBindJSON(&req)
	if err != nil {

		handleError(ctx, err)
	}

	err = h.svc.RequestToVerifyEmail(ctx, req.ProfileID)

	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}
func (h *UserHandler) RequestToVerifyPhoneNumber(ctx *gin.Context) {

	var req InstructorEmailVerification

	// Bind and validate the request
	err := ctx.ShouldBindJSON(&req)
	if err != nil {

		validationError(ctx, err)
		return
	}

	err = h.svc.RequestToVerifyPhoneNumber(ctx, req.ProfileID)

	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

func (h *UserHandler) CalculateWithdrawal(ctx *gin.Context) {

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
	amountParam := ctx.Query("amount")

	var amount float64
	_, err := fmt.Sscanf(amountParam, "%f", &amount)
	if err != nil {
		validationError(ctx, err)
		return
	}

	result, err := h.paymentService.CalculateWithdrawal(ctx, userPayload.UserId, amount)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, result)
}

func (h *UserHandler) ListOfWithdrawalsRequest(ctx *gin.Context) {

	result, err := h.paymentService.GetWithdrawalRequestsForAdmin(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	resp := withdrawalRequestListResponses(result)

	handleSuccess(ctx, resp)
}

func (h *UserHandler) WithdrawalsRequestFromID(ctx *gin.Context) {

	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		handleError(ctx, domain.ErrInvalidUUID)
		return
	}
	result, err := h.paymentService.GetWithdrawalRequestsForAdminFromID(ctx, parsedID)
	if err != nil {
		handleError(ctx, err)
		return
	}
	resp := withdrawalRequestDetailsResponse(result)

	handleSuccess(ctx, resp)
}

func (h *UserHandler) GetPlatformConstants(ctx *gin.Context) {

	response := domain.ConstantResponse{
		PlatformFeeRate:    constants.PlatformFeeRate,
		TaxWithholdingRate: constants.TaxWithholdingRate,
		ProcessingFee:      constants.ProcessingFee,
	}
	rsp := constantsResponse(&response)
	handleSuccess(ctx, rsp)
}

func (h *UserHandler) GetStudentDashBoardValue(ctx *gin.Context) {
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

	courseDetails, err := h.courseService.GetCourseProgressStatsForStudent(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, domain.ErrInvalidUUID)
		return
	}
	sessionDetails, err := h.sessionService.GetSessionStatsForStudent(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, domain.ErrInvalidUUID)
		return
	}
	resp := studentDashboardStatsResponse(courseDetails, sessionDetails)
	handleSuccess(ctx, resp)

}
