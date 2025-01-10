package service

// import (
// 	"context"
// 	"fmt"
// 	"time"

// 	"github.com/golang-jwt/jwt/v5"
// 	"main.go/internal/adapter/storage/postgres/repository"
// 	"main.go/internal/core/util"
// )

// type LoginService struct {
// 	Repo *repository.LoginRepository
// }

// func NewLoginSercive(repo *repository.LoginRepository) *LoginService {
// 	return &LoginService{Repo: repo}
// }

// type LoginRequest struct {
// 	Email    string `json:"email" binding:"required,email"`
// 	Password string `json:"password" binding:"required,min=8"`
// }

// func (s *LoginService) LoginUser(ctx context.Context, req LoginRequest) (map[string]interface{}, error) {

// 	receviedEmail, receivedPassword, err := s.Repo.GetEmailandPassword(ctx, req.Email)
// 	if err != nil {
// 		return nil, fmt.Errorf("user Doesnot exist")
// 	}

// 	match := util.CheckPasswordHash(req.Password, receivedPassword)

// 	if !match {
// 		return nil, fmt.Errorf("incorrect password")
// 	}

// 	userId, err := s.Repo.GetUserId(ctx, req.Email)
// 	{
// 		if err != nil {
// 			return nil, fmt.Errorf("user Doesnot exits")
// 		}
// 	}


// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
// 		"email":   receviedEmail,
// 		"user_id": userId,
// 		"exp":     time.Now().Add(time.Minute).Unix(),
// 	})
// 	tokenString, err := token.SignedString([]byte("biththal"))

// 	if err != nil {
// 		return nil, fmt.Errorf("error creating token")
// 	}

// 	return map[string]interface{}{
// 		"token": tokenString,
// 	}, nil
// }
