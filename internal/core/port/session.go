package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type SessionRepostory interface {
	GetInstructors(ctx context.Context) ([]domain.InstructorProfile, error)
	GetInstructorProfile(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfileDetails, error)
	CreateSessionBooking(ctx context.Context, booking *domain.Bookings) (*domain.Bookings, error)
}
type SessionService interface {
	GetInstructors(ctx context.Context) ([]domain.InstructorProfile, error)
	GetInstructorProfile(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfileDetails, error)
	CreateSessionBooking(ctx context.Context, booking *domain.Bookings) (*domain.Bookings, error)
}
