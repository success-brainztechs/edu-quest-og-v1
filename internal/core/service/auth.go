package service

import (
	"context"
	"errors"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/brainztechs/edu-quest/internal/core/util"
	"github.com/google/uuid"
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

func (as *AuthService) Login(ctx context.Context, details *domain.Login, tracking *domain.LoginTracking) (*domain.LoginResponse, error) {

	sessionID := uuid.New()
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

	accessToken, err := as.ts.CreateAccessToken(user, sessionID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := as.ts.CreateRefreshToken(ctx, user.ID, sessionID)
	if err != nil {
		return nil, err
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

	accessToken, err := as.ts.CreateAccessToken(user, rt.SessionID)
	if err != nil {
		return nil, err
	}

	return &domain.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (as *AuthService) DeleteRefreshTokenBySessionID(ctx context.Context, id uuid.UUID) error {
	return as.ts.DeleteRefreshTokenBySessionID(ctx, id)
}
