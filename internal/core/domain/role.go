package domain

import (
	"time"
)

// UserRole is an enum for user's role
type UserRole string

// UserRole enum values
const (
	ROLE_ADMIN      UserRole = "admin"
	ROLE_INSTRUCTOR UserRole = "instructor"
	ROLE_STUDENT    UserRole = "student"
)

// User is an entity that represents a user
type Role struct {
	RoleID    uint64
	RoleType  UserRole
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
