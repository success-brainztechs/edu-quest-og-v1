package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type AuditService interface {
	CreateAudit(ctx context.Context, audit *domain.AuditLog) error
}

type AuditRepository interface {
	CreateAudit(ctx context.Context, audit *domain.AuditLog) error
}
