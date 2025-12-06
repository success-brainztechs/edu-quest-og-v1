package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type HelpSupportRepository interface {
	CreateHelpTicket(ctx context.Context, req *domain.HelpSupportRequest) (*domain.HelpSupportRequest, error)
	ListSupportRequest(ctx context.Context) ([]*domain.HelpSupportRequest, error)
	SupportRequestByID(ctx context.Context, id uuid.UUID) (*domain.HelpSupportRequest, error)
	UpdateRequest(ctx context.Context, up domain.UpdateHelpAndSupport) error
}

type HelpSupportService interface {
	CreateHelpTicket(ctx context.Context, req *domain.HelpSupportRequest) (*domain.HelpSupportRequest, error)
	ListSupportRequest(ctx context.Context) ([]*domain.HelpSupportRequest, error)
	SupportRequestByID(ctx context.Context, id uuid.UUID) (*domain.HelpSupportRequest, error)
	UpdateRequest(ctx context.Context, up domain.UpdateHelpAndSupport) error
}
