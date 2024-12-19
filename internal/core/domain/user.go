package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID
	UserName  string
	Password  string
	RoleId    uint
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt time.Time
}
