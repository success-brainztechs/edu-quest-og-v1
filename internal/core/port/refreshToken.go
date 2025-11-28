package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type RefreshTokenRepository interface {
	StoreRefreshToken(ctx context.Context, data *domain.RefreshToken) (*domain.RefreshToken, error)
	FindByTokenHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
	RevokeToken(ctx context.Context, id uuid.UUID) error
	FindActiveByUserID(ctx context.Context, userID uuid.UUID) (*domain.RefreshToken, error)
	DeleteRefreshToken(ctx context.Context, id uuid.UUID) error
	FindTokenHashBySessionID(ctx context.Context, sessionID uuid.UUID) (*domain.RefreshToken, error)
	DeleteRefreshTokenBySessionID(ctx context.Context, id uuid.UUID) error
}
