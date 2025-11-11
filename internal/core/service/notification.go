package service

import (
	"context"
	"log"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type notificationService struct {
	repo    port.NotificationRepository
	senders map[string]port.NotificationSender
}

// NewNotificationService constructs a new notification service
func NewNotificationService(
	repo port.NotificationRepository,
	senders map[string]port.NotificationSender,
) port.NotificationService {
	return &notificationService{
		repo:    repo,
		senders: senders,
	}
}

// CreateNotification handles persisting and delivering notifications
func (s *notificationService) CreateNotification(ctx context.Context, notification *domain.Notification) (*domain.Notification, error) {

	notif, err := s.repo.CreateNotification(ctx, notification)
	if err != nil {
		return nil, err
	}

	if sender, ok := s.senders[notif.Channel]; ok {

		if err := sender.SendNotification(notif); err != nil {
			log.Printf("failed to send %s notification: %v", notif.Channel, err)
		}
	} else {
		log.Printf("no sender registered for channel: %s", notif.Channel)
	}

	return notif, nil
}
func (s *notificationService) GetNotificationForUser(ctx context.Context, userID uuid.UUID) ([]*domain.Notification, error) {
	return s.repo.GetNotificationForUser(ctx, userID)
}
func (s *notificationService) MarkAsRead(ctx context.Context, id uuid.UUID) error {
	return s.repo.MarkAsRead(ctx, id)
}
func (s *notificationService) MarkAllNotificationAsRead(ctx context.Context, userID uuid.UUID) error {
	return s.repo.MarkAllNotificationAsRead(ctx, userID)
}
func (s *notificationService) GetNotificationsForAdmin(ctx context.Context) ([]*domain.Notification, error) {
	return s.repo.GetNotificationsForAdmin(ctx)
}
func (s *notificationService) DeleteNotificationById(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteNotificationById(ctx, id)
}
