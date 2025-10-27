package domain

import (
	"time"

	"github.com/google/uuid"
)

type LoginTracking struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	LoginAt   time.Time `json:"login_at"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	Method    string    `json:"method"`
	Success   bool      `json:"success"`
}
