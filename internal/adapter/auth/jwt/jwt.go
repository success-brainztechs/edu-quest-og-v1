package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/brainztechs/edu-quest/internal/adapter/config"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTToken struct {
	secret      string
	duration    time.Duration
	refreshRepo port.RefreshTokenRepository
}

func New(config *config.Token, repo port.RefreshTokenRepository) (port.TokenService, error) {
	durationStr := config.Duration
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return nil, err
	}
	secret := os.Getenv("SECRET_KEY")
	if secret == "" {
		return nil, errors.New("missing JWT secret")
	}
	fmt.Println("duration is ", duration)

	return &JWTToken{
		secret:      secret,
		duration:    duration,
		refreshRepo: repo,
	}, nil
}

// CreateToken creates a new JWT token
func (jt *JWTToken) CreateAccessToken(user *domain.User) (string, error) {

	expirationTime := time.Now().Add(jt.duration)

	claims := jwt.MapClaims{
		"userId":    user.ID,
		"roleId":    user.RoleId,
		"role_type": user.Role.RoleType,
		"exp":       expirationTime.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(jt.secret))
	if err != nil {
		return "", errors.New("error creating a token")
	}

	return tokenString, nil
}

func (jt *JWTToken) VerifyAccessToken(tokenString string) (*domain.TokenPayload, error) {
	var payload domain.TokenPayload

	parsedToken, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(jt.secret), nil
	})

	if err != nil {

		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, errors.New("access token expired")
		}

		return nil, fmt.Errorf("token validation failed: %w", err)
	}

	if claims, ok := parsedToken.Claims.(jwt.MapClaims); ok && parsedToken.Valid {

		userID, ok := claims["userId"].(string)
		roleID, ok2 := claims["roleId"].(string)
		roleType, ok3 := claims["role_type"].(string)

		if !ok || !ok2 || !ok3 {
			return nil, errors.New("invalid token claims")
		}

		payload = domain.TokenPayload{
			UserId:   uuid.MustParse(userID),
			RoleId:   uuid.MustParse(roleID),
			RoleName: roleType,
		}

		return &payload, nil
	}

	return nil, errors.New("invalid token")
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
func (as *JWTToken) CreateRefreshToken(ctx context.Context, userID uuid.UUID) (*domain.RefreshToken, error) {

	raw := uuid.NewString() + uuid.NewString()
	hash := sha256.Sum256([]byte(raw))
	hashString := hex.EncodeToString(hash[:])

	rt := domain.RefreshToken{
		UserID:    userID,
		Token:     hashString,
		ExpiresAt: time.Now().Add(720 * time.Hour), // 30 days
	}

	result, err := as.refreshRepo.StoreRefreshToken(ctx, &rt)
	if err != nil {
		return nil, err
	}
	result.Token = raw

	return result, nil
}

func (as *JWTToken) HasActiveRefreshToken(ctx context.Context, userID uuid.UUID) (*domain.RefreshToken, error) {

	raw := uuid.NewString() + uuid.NewString()
	hash := sha256.Sum256([]byte(raw))
	hashString := hex.EncodeToString(hash[:])

	rt := domain.RefreshToken{
		UserID:    userID,
		Token:     hashString,
		ExpiresAt: time.Now().Add(720 * time.Hour), // 30 days
	}

	result, err := as.refreshRepo.StoreRefreshToken(ctx, &rt)
	if err != nil {
		return nil, err
	}

	return result, nil
}
func (as *JWTToken) VerifyRefreshToken(ctx context.Context, token string) (*domain.RefreshToken, error) {

	fmt.Println("this is hash before", token)
	hash := sha256.Sum256([]byte(token))
	hashString := hex.EncodeToString(hash[:])

	fmt.Println("this is hash string ", hashString)

	rt, err := as.refreshRepo.FindByTokenHash(ctx, hashString)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	if rt.RevokedAt != nil {
		return nil, errors.New("refresh token revoked")
	}

	if rt.ExpiresAt.Before(time.Now()) {

		err := as.refreshRepo.DeleteRefreshToken(ctx, rt.ID)
		if err != nil {
			return nil, errors.New("error deleting the token")
		}

		return nil, errors.New("refresh token expired")
	}

	return rt, nil
}
func (as *JWTToken) FindActiveByUserID(ctx context.Context, userID uuid.UUID) (*domain.RefreshToken, error) {
	return as.refreshRepo.FindActiveByUserID(ctx, userID)
}
