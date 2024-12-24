package domain

import (
	"time"

	"github.com/google/uuid"
)

type Profile struct {
	ID          uuid.UUID
	FirstName   string
	MiddleName  string
	LastName    string
	PhoneNumber string
	Email       string
	User_ID     uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   time.Time
}
