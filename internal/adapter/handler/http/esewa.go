package http

import (
	"strconv"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
)

type EsewaPaymentHandler struct {
	service port.EsewaService
}

func NewEsewaPaymentHandler(service port.EsewaService) *EsewaPaymentHandler {
	return &EsewaPaymentHandler{service: service}
}

type EsewaRequest struct {
	Amount     float64 `json:"amount"`
	FailureUrl string  `json:"failure_url"`
	SuccessUrl string  `json:"success_url"`
}

func (h *EsewaPaymentHandler) InitiatePayment(ctx *gin.Context) {
	var req EsewaRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	TaxAmount := 0.1 * req.Amount
	TotalAmount := TaxAmount + req.Amount

	esewaInitiationRequest := domain.EsewaPaymentInitiationRequest{
		Amount:      strconv.FormatFloat(req.Amount, 'f', -1, 64),
		FailureURL:  req.FailureUrl,
		SuccessURL:  req.SuccessUrl,
		TaxAmount:   strconv.FormatFloat(TaxAmount, 'f', -1, 64),
		TotalAmount: strconv.FormatFloat(TotalAmount, 'f', -1, 64),
	}

	res, err := h.service.Initiate(ctx, esewaInitiationRequest)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, res)
}
