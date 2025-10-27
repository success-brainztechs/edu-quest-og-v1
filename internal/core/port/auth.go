package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
)

//go:generate mockgen -source=auth.go -destination=mock/auth.go -package=mock
type TokenService interface {
	// CreateToken creates a new token for a given user
	CreateToken(user *domain.User) (string, error)
	VerifyToken(token string) (*domain.TokenPayload, error)
}

type AuthService interface {
	// Login authenticates a user by email and password and returns a token
	Login(ctx context.Context, details *domain.Login, tracking *domain.LoginTracking) (string, error)
}
