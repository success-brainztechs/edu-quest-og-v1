package service

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
)

type KhaltiPaymentService struct {
	khalti port.KhaltiClientService
}

func NewKhaltiPaymentService(khalti port.KhaltiClientService) *KhaltiPaymentService {
	return &KhaltiPaymentService{khalti: khalti}
}

func (s *KhaltiPaymentService) Initiate(ctx context.Context, req domain.PaymentInitiateRequest) (*domain.PaymentInitiateResponse, error) {

	return s.khalti.InitiatePayment(ctx, req)
}

func (s *KhaltiPaymentService) Lookup(ctx context.Context, pidx string) (*domain.PaymentLookupResponse, error) {
	return s.khalti.LookupPayment(ctx, pidx)
}
