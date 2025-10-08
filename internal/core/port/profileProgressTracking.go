package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type ProfileProgressTrackingRepository interface {
	//To insert the progress of profile setup of instructor
	InsertInstructorProfileProgress(ctx context.Context, profileProgress *domain.InstructorProfileProgress) (*domain.InstructorProfileProgress, error)

	//To select recent profile progress
	GetInstructorProfileProgress(ctx context.Context, profileId uuid.UUID) (*domain.InstructorProfileProgress, error)
}

type ProfileProgressTrackingService interface {
	// This help in tracking the progress
	InsertInstructorProfileProgress(ctx context.Context, profileProgress *domain.InstructorProfileProgress) (*domain.InstructorProfileProgress, error)

	// This helps in accessing profile Progress
	GetInstructorProfileProgress(ctx context.Context, profileId uuid.UUID) (*domain.InstructorProfileProgress, error)

	//This is just for tracking the progress
	TrackInstructorProfileProgress(ctx context.Context, profileProgress *domain.InstructorProfileProgress, user_id uuid.UUID) (*domain.InstructorProfileProgress, error)
}
