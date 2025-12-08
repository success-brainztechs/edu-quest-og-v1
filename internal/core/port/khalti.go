package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type KhaltiClientService interface {
	InitiatePayment(ctx context.Context, req domain.PaymentInitiateRequest) (*domain.PaymentInitiateResponse, error)
	LookupPayment(ctx context.Context, pidx string) (*domain.PaymentLookupResponse, error)
}
type KhaltiService interface {
	Initiate(ctx context.Context, req domain.PaymentInitiateRequest) (*domain.PaymentInitiateResponse, error)
	Lookup(ctx context.Context, pidx string) (*domain.PaymentLookupResponse, error)
}
