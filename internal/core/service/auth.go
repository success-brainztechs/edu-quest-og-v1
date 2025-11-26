package service

import (
	"context"
	"errors"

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

// func (as *AuthService) Login(ctx context.Context, details *domain.Login, tracking *domain.LoginTracking) (string, error) {

// 	user, err := as.Repo.GetUserByUserName(ctx, details.Email)

// 	if err != nil {

// 		return "", domain.ErrDataNotFound
// 	}

// 	tracking.UserID = user.ID

// 	err = util.CheckPasswordHash(details.Password, user.Password)
// 	if err != nil {

// 		tracking.Success = false

// 		_ = as.loginTracking.InsertLogin(ctx, tracking)

// 		return "", err

// 	}
// 	tracking.Success = true

// 	err = as.loginTracking.InsertLogin(ctx, tracking)
// 	if err != nil {
// 		return "", err
// 	}

// 	accessToken, err := as.ts.CreateAccessToken(user)
// 	if err != nil {

// 		return "", err
// 	}

// 	return accessToken, nil

// }
func (as *AuthService) Login(ctx context.Context, details *domain.Login, tracking *domain.LoginTracking) (*domain.LoginResponse, error) {

	user, err := as.Repo.GetUserByUserName(ctx, details.Email)
	if err != nil {
		return nil, domain.ErrDataNotFound
	}

	tracking.UserID = user.ID

	err = util.CheckPasswordHash(details.Password, user.Password)
	if err != nil {
		tracking.Success = false
		_ = as.loginTracking.InsertLogin(ctx, tracking)
		return nil, err
	}

	tracking.Success = true
	err = as.loginTracking.InsertLogin(ctx, tracking)
	if err != nil {
		return nil, err
	}

	accessToken, err := as.ts.CreateAccessToken(user)
	if err != nil {
		return nil, err
	}

	existingRT, err := as.ts.FindActiveByUserID(ctx, user.ID)

	var refreshToken *domain.RefreshToken

	if err == nil && existingRT != nil {

		refreshToken = existingRT

	} else {
		refreshToken, err = as.ts.CreateRefreshToken(ctx, user.ID)
		if err != nil {
			return nil, err
		}
	}

	return &domain.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken.Token,
	}, nil
}
func (as *AuthService) Refresh(ctx context.Context, refreshToken string) (*domain.LoginResponse, error) {

	rt, err := as.ts.VerifyRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	user, err := as.Repo.GetUserByUserID(ctx, rt.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	accessToken, err := as.ts.CreateAccessToken(user)
	if err != nil {
		return nil, err
	}

	return &domain.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
