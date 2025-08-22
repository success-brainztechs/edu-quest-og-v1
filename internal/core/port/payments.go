package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type PaymentRepository interface {
	CreatePaymentRecord(ctx context.Context, payment *domain.Payment) (uuid.UUID, error)
	GetTotalRevenue(ctx context.Context, userID uuid.UUID) (float64, error)
}

type PaymentService interface {
	CreatePaymentRecord(ctx context.Context, payment *domain.Payment) (uuid.UUID, error)
	GetTotalRevenue(ctx context.Context, userID uuid.UUID) (float64, error)
}
