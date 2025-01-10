package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"main.go/internal/adapter/config"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type JWTToken struct {
	secret   string
	duration time.Duration
}

func New(config *config.Token) (port.TokenService, error) {
	durationStr := config.Duration
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return nil, err
	}
	secret := os.Getenv("SECRET_KEY")
	if secret == "" {
		return nil, errors.New("missing JWT secret")
	}

	return &JWTToken{
		secret:   secret,
		duration: duration,
	}, nil
}

// CreateToken creates a new JWT token
func (jt *JWTToken) CreateToken(user *domain.User) (string, error) {

	claims := jwt.MapClaims{
		"userId": user.ID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(jt.secret))
	if err != nil {
		return "", errors.New("Error creating a token")
	}

	return tokenString, nil
}
