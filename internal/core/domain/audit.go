package domain

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	Id         uuid.UUID      `json:"id"`
	ActorId    uuid.UUID      `json:"actor_id"`
	ActorRole  string         `json:"actor_role"`
	EntityType string         `json:"entity_type"`
	EntityId   uuid.UUID      `json:"entity_id"`
	Action     string         `json:"action"`
	DiffJson   map[string]any `json:"diff_json"`
	IpAddress  string         `json:"ip_address"`
	UserAgent  string         `json:"user_agent"`
	OccurredAt time.Time      `json:"occurred_at"`
}
type AuditDiff struct {
	Before any `json:"before"`
	After  any `json:"after"`
}

type Meta struct {
	UserAgent string
	IPAddress string
	UserID    uuid.UUID
}
