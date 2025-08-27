package service

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type ProfileProgressTrackingService struct {
	repo port.ProfileProgressTrackingRepository
}

func NewProfileProgressTrackingService(repo port.ProfileProgressTrackingRepository) *ProfileProgressTrackingService {
	return &ProfileProgressTrackingService{
		repo: repo,
	}
}

func (p *ProfileProgressTrackingService) GetInstructorProfileProgress(ctx context.Context, profileId uuid.UUID) (*domain.InstructorProfileProgress, error) {
	return p.repo.GetInstructorProfileProgress(ctx, profileId)
}

func (p *ProfileProgressTrackingService) InsertInstructorProfileProgress(ctx context.Context, profileProgress *domain.InstructorProfileProgress) (*domain.InstructorProfileProgress, error) {
	return p.repo.InsertInstructorProfileProgress(ctx, profileProgress)
}
