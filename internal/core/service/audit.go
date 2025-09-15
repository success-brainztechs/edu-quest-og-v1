package service

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
)

type AduitService struct {
	repo port.AuditRepository
}

func NewAuditService(repo port.AuditRepository) *AduitService {
	return &AduitService{
		repo,
	}
}

func (s *AduitService) CreateAudit(ctx context.Context, audit *domain.AuditLog) error {
	return s.repo.CreateAudit(ctx, audit)
}
