package domain

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	Id         uuid.UUID
	ActorId    uuid.UUID
	ActorRole  string
	EntityType string
	EntityId   uuid.UUID
	Action     string
	DiffJson   []byte
	IpAddress  []byte
	UserAgent  string
	OccurredAt time.Time
}
