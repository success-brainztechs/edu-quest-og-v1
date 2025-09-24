package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type NotificationRepository interface {
	CreateNotification(ctx context.Context, notification *domain.Notification) (*domain.Notification, error)
}

// NotificationService is an interface for interacting with persona-related business logic
type NotificationService interface {
	CreateNotification(ctx context.Context, notification *domain.Notification) (*domain.Notification, error)
}

type NotificationSender interface {
	SendNotification(notification *domain.Notification) error
}
