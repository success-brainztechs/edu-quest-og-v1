package service

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
)

type EsewaPaymentService struct {
	Esewa port.EsewaClientService
}

func NewEsewaPaymentService(Esewa port.EsewaClientService) *EsewaPaymentService {
	return &EsewaPaymentService{Esewa: Esewa}
}

func (s *EsewaPaymentService) Initiate(ctx context.Context, req domain.EsewaPaymentInitiationRequest) (*domain.EsewaPaymentInitiationResponse, error) {
	return s.Esewa.InitiatePayment(ctx, req)
}
