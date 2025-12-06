package service

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type HelpSupportService struct {
	repo port.HelpSupportRepository
}

func NewHelpSupportService(repo port.HelpSupportRepository) *HelpSupportService {
	return &HelpSupportService{repo: repo}
}
func (s *HelpSupportService) CreateHelpTicket(ctx context.Context, req *domain.HelpSupportRequest) (*domain.HelpSupportRequest, error) {
	return s.repo.CreateHelpTicket(ctx, req)
}
func (s *HelpSupportService) ListSupportRequest(ctx context.Context) ([]*domain.HelpSupportRequest, error) {
	return s.repo.ListSupportRequest(ctx)
}
func (s *HelpSupportService) SupportRequestByID(ctx context.Context, id uuid.UUID) (*domain.HelpSupportRequest, error) {
	return s.repo.SupportRequestByID(ctx, id)
}
func (s *HelpSupportService) UpdateRequest(ctx context.Context, up domain.UpdateHelpAndSupport) error {
	return s.repo.UpdateRequest(ctx, up)
}
