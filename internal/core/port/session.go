package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type SessionRepostory interface {
	GetInstructorsBYProfileID(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfile, error)
	GetInstructors(ctx context.Context) ([]domain.InstructorProfile, error)
}
type SessionService interface {
	GetInstructorsBYProfileID(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfile, error)
	GetInstructors(ctx context.Context) ([]domain.InstructorProfile, error)
}
