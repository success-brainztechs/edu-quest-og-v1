package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type LoginTrackingRepository interface {
	InsertLogin(ctx context.Context, record *domain.LoginTracking) error
}
type LoginTrackingService interface {
	InsertLogin(ctx context.Context, record *domain.LoginTracking) error
}
