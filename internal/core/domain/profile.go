package domain

import (
	"time"

	"github.com/google/uuid"
)

type Profile struct {
	ID          uuid.UUID `json:"id"`
	FirstName   string    `json:"first_name"`
	MiddleName  string
	LastName    string
	PhoneNumber string
	Email       string
	Bio         string
	User_ID     uuid.UUID
	Designation string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   time.Time
}
