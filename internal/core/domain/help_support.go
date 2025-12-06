package domain

import (
	"time"

	"github.com/google/uuid"
)

type HelpSupportRequest struct {
	ID          uuid.UUID
	FullName    string
	Email       string
	PhoneNumber string
	Department  string
	Subject     string
	Message     string
	Status      string
	UpdatedBy   uuid.NullUUID
	Reply       string
	Note        *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
type UpdateHelpAndSupport struct {
	ID        uuid.UUID
	Status    string
	Reply     string
	Note      *string
	UpdatedBy uuid.UUID
}
