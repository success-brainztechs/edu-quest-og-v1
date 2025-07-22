package domain

import "github.com/google/uuid"

// TokenPayload is an entity that represents the payload of the token
type TokenPayload struct {
	UserId   uuid.UUID `json:"user_id"`
	RoleId   uuid.UUID `json:"role_id"`
	RoleName string    `json:"role_name"`
}
