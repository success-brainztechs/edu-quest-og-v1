package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"main.go/internal/adapter/storage/postgres/repository"
)

type LoginService struct {
	Repo *repository.LoginRepository
}

func NewLoginSercive(repo *repository.LoginRepository) *LoginService {
	return &LoginService{Repo: repo}

}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

func (s *LoginService) LoginUser(ctx context.Context, req LoginRequest) (map[string]interface{}, error) {

	receviedEmail, receivedPassword, err := s.Repo.GetEmailandPassword(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("USER DOESNOT EXIST")
	}

	match := CheckPasswordHash(req.Password, receivedPassword)

	if !match {
		return nil, fmt.Errorf("hash different")
	}

	fname, lname, user_id, err := s.Repo.GetDetails(ctx, req.Email)
	{
		if err != nil {
			return nil, fmt.Errorf("user Doesnot  EXIST")
		}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email":    receviedEmail,
		"user_id":  user_id,
		"username": fname,
		"lastname": lname,
		"exp":      time.Now().Add(time.Minute).Unix(),
	})
	tokenString, err := token.SignedString([]byte("biththal"))

	if err != nil {
		return nil, fmt.Errorf("Error creating token")
	}

	return map[string]interface{}{
		"token": tokenString,
	}, nil
}

func CheckPasswordHash(password string, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
