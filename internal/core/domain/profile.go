package domain

import (
	"time"

	"github.com/google/uuid"
)

type Profile struct {
	ID              uuid.UUID `json:"id"`
	FirstName       string    `json:"first_name"`
	MiddleName      string    `json:"middle_name"`
	LastName        string    `json:"last_name"`
	PhoneNumber     string    `json:"phone_number"`
	Email           string    `json:"email"`
	Bio             string    `json:"bio"`
	UserID          uuid.UUID `json:"user_id"`
	LinkedIn        string    `json:"linkedin"`
	Address         string    `json:"address"`
	Country         string    `json:"country"`
	Website         string    `json:"website"`
	Designation     string    `json:"designation"`
	ProfilePic      string    `json:"profile_pic"`
	IsEmailVerified bool      `json:"is_email_verified"`
	IsPhoneVerified bool      `json:"is_phone_verified"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	DeletedAt       time.Time `json:"deleted_at"`
}
type ProfileWithRole struct {
	Profile
	RoleType string
}
