package service

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type PaymentService struct {
	Repo port.PaymentRepository
}

func NewPaymentService(repo port.PaymentRepository) *PaymentService {
	return &PaymentService{
		Repo: repo,
	}
}

func (s *PaymentService) CreatePaymentRecord(ctx context.Context, payment *domain.Payment) (uuid.UUID, error) {
	return s.Repo.CreatePaymentRecord(ctx, payment)
}
func (s *PaymentService) GetTotalRevenue(ctx context.Context, userID uuid.UUID) (float64, error) {
	return s.Repo.GetTotalRevenue(ctx, userID)
}
