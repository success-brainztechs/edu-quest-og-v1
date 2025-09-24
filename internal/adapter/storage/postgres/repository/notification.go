package repository

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type NotificationRepository struct {
	db *postgres.DB
}

// NewNotificationRepository creates a new Notification repository instance
func NewNotificationRepository(db *postgres.DB) *NotificationRepository {
	return &NotificationRepository{
		db,
	}
}

// CreateNotification creates a new notification record in the database
func (nr *NotificationRepository) CreateNotification(ctx context.Context, data *domain.Notification) (*domain.Notification, error) {
	query, args, err := sq.Insert("notifications").
		Columns("title",
			"subtitle",
			"channel",
			"event_type",
			"category",
			"status",
			"receiver_id",
			"receiver",
			"target",
			"sender",
			"metadata",
			"created_at").
		Values(data.Title,
			data.Subtitle,
			data.Channel,
			data.EventType,
			data.Category,
			data.Status,
			data.ReceiverID,
			data.Receiver,
			data.Target,
			data.Sender,
			data.Metadata,
			time.Now()).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = nr.db.QueryRow(ctx, query, args...).Scan(
		&data.ID,
	)
	if err != nil {
		return nil, err
	}

	return data, nil
}
