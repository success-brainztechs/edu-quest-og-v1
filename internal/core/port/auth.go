package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

//go:generate mockgen -source=auth.go -destination=mock/auth.go -package=mock
type TokenService interface {
	//	FindByTokenHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
	CreateAccessToken(user *domain.User, sessionID uuid.UUID) (string, error)
	VerifyAccessToken(token string) (*domain.TokenPayload, error)
	CreateRefreshToken(ctx context.Context, userID, sessionID uuid.UUID) (*domain.RefreshToken, error)
	VerifyRefreshToken(ctx context.Context, token string) (*domain.RefreshToken, error)
	FindActiveByUserID(ctx context.Context, userID uuid.UUID) (*domain.RefreshToken, error)
	FindTokenHashBySessionID(ctx context.Context, sessionID uuid.UUID) (*domain.RefreshToken, error)
	DeleteRefreshTokenBySessionID(ctx context.Context, id uuid.UUID) error
}

type AuthService interface {
	// Login authenticates a user by email and password and returns a token
	Login(ctx context.Context, details *domain.Login, tracking *domain.LoginTracking) (*domain.LoginResponse, error)
	Refresh(ctx context.Context, refreshToken string) (*domain.LoginResponse, error)
	DeleteRefreshTokenBySessionID(ctx context.Context, id uuid.UUID) error
}
