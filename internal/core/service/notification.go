package service

import (
	"context"
	"log"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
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
