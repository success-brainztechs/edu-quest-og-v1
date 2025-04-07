package auth

import (
	"errors"
	"os"
	"time"

	"github.com/brainztechs/edu-quest/internal/adapter/config"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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
		"userId":    user.ID,
		"roleId":    user.RoleId,
		"role_type": user.Role.RoleType,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(jt.secret))
	if err != nil {
		return "", errors.New("error creating a token")
	}

	return tokenString, nil
}

func (jt *JWTToken) VerifyToken(tokenString string) (*domain.TokenPayload, error) {
	var payload domain.TokenPayload

	parsedToken, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Ensure the signing method is as expected
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(jt.secret), nil
	})

	if err != nil {
		return nil, errors.New("failed to parse token")
	}

	// Extract claims if the token is valid
	if claims, ok := parsedToken.Claims.(jwt.MapClaims); ok && parsedToken.Valid {
		userID, ok := claims["userId"].(string)
		if !ok {
			return nil, errors.New("invalid user ID in token")
		}

		roleID, ok := claims["roleId"].(string)
		if !ok {
			return nil, errors.New("invalid role in token")
		}
		roletype, ok := claims["role_type"].(string)
		if !ok {
			return nil, errors.New("invalid role in token")
		}

		// Populate the payload with extracted values
		payload = domain.TokenPayload{
			UserId:   uuid.MustParse(userID),
			RoleId:   uuid.MustParse(roleID),
			RoleName: roletype,
		}
		return &payload, nil
	}

	return nil, errors.New("invalid token")
}
