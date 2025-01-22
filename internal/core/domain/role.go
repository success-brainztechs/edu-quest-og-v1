package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserRole string

type Role struct {
	ID        uuid.UUID
	RoleType  string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
