package http

import (
	"fmt"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PaymentHandler struct {
	svc port.PaymentService
}

func NewPaymentHandler(svc port.PaymentService) *PaymentHandler {
	return &PaymentHandler{
		svc: svc,
	}
}

type BankRequest struct {
	AccountHolderName string `json:"account_holder_name"`
	BankName          string `json:"bank_name"`
	AccountNumber     string `json:"account_number"`
	AccountType       string `json:"account_type"`
}

func (h *PaymentHandler) CreateBankRecord(ctx *gin.Context) {
	var req BankRequest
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

	err := ctx.BindJSON(&req)
	if err != nil {
		validationError(ctx, err)
		return
	}
	bankrequest := &domain.BankRecord{
		AccountHolderName:   req.AccountHolderName,
		BankName:            req.BankName,
		AccountNumber:       req.AccountNumber,
		AccountType:         req.AccountType,
		InstructorProfileId: userPayload.UserId,
	}
	Id, err := h.svc.CreateBankRecord(ctx, bankrequest)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, Id)

}
func (h *PaymentHandler) CalculateWithdrawal(ctx *gin.Context) {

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

	result, err := h.svc.CalculateWithdrawal(ctx, userPayload.UserId, amount)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, result)
}

type WithdrawalInputRequest struct {
	Amount        float64 `json:"amount" binding:"required"`
	PaymentMethod string  `json:"payment_method" binding:"required"`
	Notes         string  `json:"notes"`
}

func (h *PaymentHandler) RequestWithdrawal(ctx *gin.Context) {
	var req WithdrawalInputRequest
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
	if err := ctx.ShouldBindJSON(&req); err != nil {
		handleError(ctx, err)
		return
	}
	input := domain.RequestWithdrawalInput{
		InstructorProfileID: userPayload.UserId,
		Amount:              req.Amount,
		PaymentMethod:       req.PaymentMethod,
		Notes:               req.Notes,
	}

	err := h.svc.RequestWithdrawal(ctx, &input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}
func (h *PaymentHandler) ListOfWithdrawalsRequestForAdmin(ctx *gin.Context) {

	result, err := h.svc.GetWithdrawalRequestsForAdmin(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	resp := withdrawalRequestListResponses(result)

	handleSuccess(ctx, resp)
}

type Withdrawal struct {
	InstructorProfileID uuid.UUID
}

// func (h *PaymentHandler) WithdrawalsRequestFromIDForAdmin(ctx *gin.Context) {

// 	id := ctx.Param("id")

// 	parsedID, err := uuid.Parse(id)
// 	if err != nil {
// 		handleError(ctx, domain.ErrInvalidUUID)
// 		return
// 	}
// 	result, err := h.svc.GetWithdrawalRequestsForAdminFromID(ctx, parsedID)
// 	if err != nil {
// 		handleError(ctx, err)
// 		return
// 	}
// 	resp := withdrawalRequestDetailsResponse(result)

// 	handleSuccess(ctx, resp)
// }

type SettleWithdrawalRequest struct {
	RequestedAmount     float64   `json:"requested_amount"`
	AdminID             uuid.UUID `json:"admin_id"`
	WithdrawalID        uuid.UUID `json:"withdrawal_id"`
	InstructorProfileId uuid.UUID `json:"instructor_profile_id"`
}

func (h *PaymentHandler) SettleInstructorWithdrawalRequest(ctx *gin.Context) {
	var req SettleWithdrawalRequest

	id := ctx.Param("withdraw_request_id")
	parsedID, err := uuid.Parse(id)
	if err != nil {

		handleError(ctx, domain.ErrInvalidUUID)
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
	if err := ctx.ShouldBindJSON(&req); err != nil {
		handleError(ctx, err)
		return
	}
	input := domain.UpdatewithdrawalRequest{
		RequestedAmount:     req.RequestedAmount,
		AdminID:             userPayload.UserId,
		WithdrawalID:        parsedID,
		InstructorProfileId: req.InstructorProfileId,
	}

	err = h.svc.MarkWithdrawalAsCompleted(ctx, &input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}
func (h *PaymentHandler) ListOfWithdrawalsRequestForInstructor(ctx *gin.Context) {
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

	result, err := h.svc.GetWithdrawalRequestsForInstructor(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, result)
}
func (h *PaymentHandler) CancelWithdrawRequest(ctx *gin.Context) {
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
	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		handleError(ctx, domain.ErrInvalidUUID)
		return
	}
	err = h.svc.CancelWithdrawal(ctx, &domain.CancelwithdrawalRequest{
		WithdrawalID:        parsedID,
		InstructorProfileId: userPayload.UserId})
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)
}
func (h *PaymentHandler) GetWithdrawalRequestByIdForInstructor(ctx *gin.Context) {

	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		handleError(ctx, domain.ErrInvalidUUID)
		return
	}
	result, err := h.svc.GetWithdrawalRequestsForInstructorFromID(ctx, parsedID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	resp := instructorWithdrawalRequestDetailsResponse(result)
	handleSuccess(ctx, resp)
}

func (h *PaymentHandler) ApproveWithdrawalRequest(ctx *gin.Context) {

	id := ctx.Param("id")
	parsedID, err := uuid.Parse(id)
	if err != nil {
		handleError(ctx, domain.ErrInvalidUUID)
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

	err = h.svc.MarkWithdrawalAsProcessing(ctx, &domain.ApproveWithdrawalRequest{
		WithdrawalID: parsedID,
		AdminID:      userPayload.UserId,
	})
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

type UpdateConstantRequest struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value" binding:"required"`
}

func (h *PaymentHandler) GetConstants(ctx *gin.Context) {

	c, err := h.svc.GetConstants(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, systemConstantMapResponse(c))
}
func (h *PaymentHandler) UpdateConstant(ctx *gin.Context) {
	var req UpdateConstantRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	err := h.svc.UpdateConstant(ctx, &domain.UpdateConstant{Key: req.Key, Value: req.Value})

	if err != nil {
		handleSuccess(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}
func (h *PaymentHandler) CreateConstants(ctx *gin.Context) {
	var req UpdateConstantRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	c, err := h.svc.CreateConstant(ctx, domain.UpdateConstant{Key: req.Key, Value: req.Value})

	if err != nil {
		handleSuccess(ctx, err)
		return
	}

	handleSuccess(ctx, c)
}

func (h *PaymentHandler) CheckIfBankExistsOfInstructor(ctx *gin.Context) {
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
	_, err := h.svc.HasBankAccount(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}
func (h *PaymentHandler) GetInstructorRevenue(ctx *gin.Context) {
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
	data, err := h.svc.GetInstructorRevenue(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}
	resp := NewInstructorRevenueResponse(data)

	handleSuccess(ctx, resp)
}
func (h *PaymentHandler) GetAdminDashboardRevenue(ctx *gin.Context) {

	data, err := h.svc.GetDashboardRevenue(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}
	resp := NewAdminDashboardResponse(data)

	handleSuccess(ctx, resp)
}
func (h *PaymentHandler) GetBankAccountByInstructor(ctx *gin.Context) {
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

	account, err := h.svc.GetBankAccountByInstructor(ctx, userPayload.UserId)
	if err != nil {
		handleError(ctx, err)
		return
	}

	res := NewInstructorBankDetailsResponse(account)

	handleSuccess(ctx, res)
}
func (h *PaymentHandler) UpdateBankRecord(ctx *gin.Context) {

	id := ctx.Param("id")

	parsedID, err := uuid.Parse(id)
	if err != nil {
		validationError(ctx, domain.ErrInvalidUUID)
		return
	}
	var req BankRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	bankRequest := &domain.BankRecord{
		Id:                parsedID,
		AccountHolderName: req.AccountHolderName,
		BankName:          req.BankName,
		AccountNumber:     req.AccountNumber,
		AccountType:       req.AccountType,
	}

	err = h.svc.UpdateBankAccount(ctx, bankRequest)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

type SessionInitiattionRequest struct {
	ProductType string `json:"product_type"`
	ProductId   string `json:"product_id"`
}

func (h *PaymentHandler) InitiateCheckoutSession(ctx *gin.Context) {
	var req SessionInitiattionRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	parsedProductId, err := uuid.Parse(req.ProductId)
	if err != nil {
		validationError(ctx, err)
		return
	}

	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	tokenPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	checkout_session := &domain.CheckoutSession{
		ProductId:   parsedProductId,
		ProductType: req.ProductType,
		UserId:      tokenPayload.UserId,
	}

	checkout_session, err = h.svc.CreateCheckoutSession(ctx, checkout_session)
	if err != nil {
		handleError(ctx, err)
		return
	}

	rsp := CreateCheckoutSessionResponse(checkout_session)
	handleSuccess(ctx, rsp)
}

type PaymentInitiationRequest struct {
	SessionId     string `json:"session_id"`
	PaymentType   string `json:"payment_type"`
	PaymentMethod string `json:"payment_method"`
	ProductType   string `json:"product_type"`
	ProductId     string `json:"product_id"`
}

func (h *PaymentHandler) InitiatePayment(ctx *gin.Context) {
	var req PaymentInitiationRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	parsedProductId, err := uuid.Parse(req.ProductId)
	if err != nil {
		validationError(ctx, err)
		return
	}

	parsedSessionId, err := uuid.Parse(req.SessionId)
	if err != nil {
		validationError(ctx, err)
		return
	}

	payload, exists := ctx.Get("authorization_payload")
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	tokenPayload, ok := payload.(*domain.TokenPayload)

	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	payment := &domain.Payment{
		CheckoutSessionId: parsedSessionId,
		PaymentType:       req.PaymentType,
		PaymentMethod:     req.PaymentMethod,
		ReferenceID:       parsedProductId,
		ReferenceType:     req.ProductType,
		UserID:            tokenPayload.UserId,
	}

	response, err := h.svc.InitiatePayment(ctx, payment)
	if err != nil {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	rsp := CreateInitiatePaymentResponse(response)
	handleSuccess(ctx, rsp)
}
