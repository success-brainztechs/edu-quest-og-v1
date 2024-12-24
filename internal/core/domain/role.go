package domain

import (
	"time"

	"github.com/google/uuid"
)

// UserRole is an enum for user's role
type UserRole string

// UserRole enum values
const (
	ROLE_ADMIN      UserRole = "ROLE_ADMIN"
	ROLE_INSTRUCTOR UserRole = "ROLE_INSTRUCTOR"
	ROLE_STUDENT    UserRole = "ROLE_STUDENT"
)

// User is an entity that represents a user
type Role struct {
	ID        uuid.UUID
	RoleType  UserRole
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
