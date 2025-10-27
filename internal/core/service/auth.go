package service

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/brainztechs/edu-quest/internal/core/util"
)

type AuthService struct {
	Repo          port.UserRepository
	ts            port.TokenService
	loginTracking port.LoginTrackingService
}

func NewAuthService(repo port.UserRepository, ts port.TokenService, lt port.LoginTrackingService) *AuthService {
	return &AuthService{
		repo,
		ts,
		lt,
	}
}

func (as *AuthService) Login(ctx context.Context, details *domain.Login, tracking *domain.LoginTracking) (string, error) {

	user, err := as.Repo.GetUserByUserName(ctx, details.Email)

	if err != nil {

		return "", domain.ErrDataNotFound
	}

	tracking.UserID = user.ID

	err = util.CheckPasswordHash(details.Password, user.Password)
	if err != nil {

		tracking.Success = false

		_ = as.loginTracking.InsertLogin(ctx, tracking)

		return "", err

	}
	tracking.Success = true

	err = as.loginTracking.InsertLogin(ctx, tracking)
	if err != nil {
		return "", err
	}

	accessToken, err := as.ts.CreateToken(user)
	if err != nil {

		return "", err
	}

	return accessToken, nil

}
