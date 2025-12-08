package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type EsewaClientService interface {
	InitiatePayment(ctx context.Context, req domain.EsewaPaymentInitiationRequest) (*domain.EsewaPaymentInitiationResponse, error)
}

type EsewaService interface {
	Initiate(ctx context.Context, req domain.EsewaPaymentInitiationRequest) (*domain.EsewaPaymentInitiationResponse, error)
}
