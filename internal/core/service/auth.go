package service

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/brainztechs/edu-quest/internal/core/util"
)

type AuthService struct {
	Repo port.UserRepository
	ts   port.TokenService
}

func NewAuthService(repo port.UserRepository, ts port.TokenService) *AuthService {
	return &AuthService{
		repo,
		ts,
	}
}

func (as *AuthService) Login(ctx context.Context, email, password string) (string, error) {

	var user *domain.User

	user, err := as.Repo.GetUserByUserName(ctx, email)

	if err != nil {
		return "", domain.ErrDataNotFound
	}

	err = util.CheckPasswordHash(password, user.Password)
	if err != nil {
		return "", domain.ErrDataNotFound

	}
	accessToken, err := as.ts.CreateToken(user)
	if err != nil {
		return "", err
	}

	return accessToken, nil

}
