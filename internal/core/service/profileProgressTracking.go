package service

import (
	"context"
	"errors"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type ProfileProgressTrackingService struct {
	repo     port.ProfileProgressTrackingRepository
	userRepo port.UserRepository
}

func NewProfileProgressTrackingService(repo port.ProfileProgressTrackingRepository, userRepo port.UserRepository) *ProfileProgressTrackingService {
	return &ProfileProgressTrackingService{
		repo:     repo,
		userRepo: userRepo,
	}
}

func (p *ProfileProgressTrackingService) GetInstructorProfileProgress(ctx context.Context, profileId uuid.UUID) (*domain.InstructorProfileProgress, error) {
	return p.repo.GetInstructorProfileProgress(ctx, profileId)
}

func (p *ProfileProgressTrackingService) InsertInstructorProfileProgress(ctx context.Context, profileProgress *domain.InstructorProfileProgress) (*domain.InstructorProfileProgress, error) {
	return p.repo.InsertInstructorProfileProgress(ctx, profileProgress)
}

func (p *ProfileProgressTrackingService) TrackInstructorProfileProgress(ctx context.Context, profileProgress *domain.InstructorProfileProgress, user_id uuid.UUID) (*domain.InstructorProfileProgress, error) {
	// Get the profile_id
	profile_id, err := p.userRepo.GetProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	profileProgress.ProfileId = *profile_id

	return p.InsertInstructorProfileProgress(ctx, profileProgress)
}
