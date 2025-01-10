package service

import (
	"context"
	"errors"

	"main.go/internal/adapter/storage/postgres/repository"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
	"main.go/internal/core/util"
)

type AuthService struct {
	Repo *repository.UserRepository
	ts   port.TokenService
}

func NewAuthService(repo *repository.UserRepository, ts port.TokenService) *AuthService {
	return &AuthService{
		repo,
		ts,
	}
}

func (as *AuthService) Login(ctx context.Context, email, password string) (string, error) {

	var user *domain.User

	user, err := as.Repo.GetUserByUserName(ctx, email)

	if err != nil {
		return "", err
	}

	err = util.CheckPasswordHash(password, user.Password)
	if err != nil {
		return "", errors.New("invalid email or password")

	}
	accessToken, err := as.ts.CreateToken(user)
	if err != nil {
		return "", err
	}

	return accessToken, nil

}
