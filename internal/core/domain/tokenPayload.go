package domain

import (
	"time"

	"github.com/google/uuid"
)

// TokenPayload is an entity that represents the payload of the token
type TokenPayload struct {
	UserId   uuid.UUID `json:"user_id"`
	RoleId   uuid.UUID `json:"role_id"`
	RoleName string    `json:"role_name"`
}
type RefreshToken struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Token     string     `json:"token"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at"`
}
