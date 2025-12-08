package http

import (
	"net/http"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
)

type KhaltiPaymentHandler struct {
	service port.KhaltiService
}

func NewKhaltiPaymentHandler(service port.KhaltiService) *KhaltiPaymentHandler {
	return &KhaltiPaymentHandler{service: service}
}

func (h *KhaltiPaymentHandler) InitiatePayment(ctx *gin.Context) {
	var req domain.PaymentInitiateRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	res, err := h.service.Initiate(ctx, req)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, res)
}

func (h *KhaltiPaymentHandler) LookupPayment(ctx *gin.Context) {
	pidx := ctx.Query("pidx")
	if pidx == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "pidx is required"})
		return
	}

	res, err := h.service.Lookup(ctx, pidx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, res)
}
