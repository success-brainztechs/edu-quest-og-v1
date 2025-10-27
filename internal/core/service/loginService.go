package service

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
)

type LoginTrackingService struct {
	loginRepo port.LoginTrackingRepository
}

func NewLoginTrackingService(lr port.LoginTrackingRepository) *LoginTrackingService {
	return &LoginTrackingService{loginRepo: lr}
}
func (s *LoginTrackingService) InsertLogin(ctx context.Context, record *domain.LoginTracking) error {
	return s.loginRepo.InsertLogin(ctx, record)

}
