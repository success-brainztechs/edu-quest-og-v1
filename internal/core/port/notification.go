package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type NotificationRepository interface {
	CreateNotification(ctx context.Context, notification *domain.Notification) (*domain.Notification, error)
	GetNotificationForUser(ctx context.Context, userID uuid.UUID) ([]*domain.Notification, error)
	GetNotificationsForAdmin(ctx context.Context) ([]*domain.Notification, error)
	MarkAsRead(ctx context.Context, id uuid.UUID) error
	MarkAllNotificationAsRead(ctx context.Context, userID uuid.UUID) error
	DeleteNotificationById(ctx context.Context, id uuid.UUID) error
}

// NotificationService is an interface for interacting with persona-related business logic
type NotificationService interface {
	CreateNotification(ctx context.Context, notification *domain.Notification) (*domain.Notification, error)
	GetNotificationForUser(ctx context.Context, userID uuid.UUID) ([]*domain.Notification, error)
	GetNotificationsForAdmin(ctx context.Context) ([]*domain.Notification, error)
	MarkAsRead(ctx context.Context, id uuid.UUID) error
	MarkAllNotificationAsRead(ctx context.Context, userID uuid.UUID) error
	DeleteNotificationById(ctx context.Context, id uuid.UUID) error
}

type NotificationSender interface {
	SendNotification(notification *domain.Notification) error
}
