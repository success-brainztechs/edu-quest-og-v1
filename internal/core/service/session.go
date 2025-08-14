package service

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type SessionService struct {
	repo port.SessionRepostory
}

func NewSessionService(repo port.SessionRepostory) *SessionService {
	return &SessionService{
		repo: repo,
	}
}
func (s *SessionService) GetInstructors(ctx context.Context) ([]domain.InstructorProfile, error) {
	return s.repo.GetInstructors(ctx)
}
func (s *SessionService) GetInstructorsBYProfileID(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfile, error) {
	return s.repo.GetInstructorsBYProfileID(ctx, profileID)
}
