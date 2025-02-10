package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID
	UserName  string
	Password  string
	RoleId    uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
	Role      *Role
}

type UserAggregate struct {
	User     User
	RoleType string
	Profile  *Profile
}
type InstructorName struct {
	InstructorName string
}
