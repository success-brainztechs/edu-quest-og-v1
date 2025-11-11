package repository

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type NotificationRepository struct {
	db *postgres.DB
}

func NewNotificationRepository(db *postgres.DB) *NotificationRepository {
	return &NotificationRepository{
		db,
	}
}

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

func (nr *NotificationRepository) GetNotificationForUser(ctx context.Context, userID uuid.UUID) ([]*domain.Notification, error) {

	query, args, err := sq.
		Select("ID", "TITLE", "SUBTITLE", "STATUS").
		From("NOTIFICATIONS").
		Where(sq.Eq{"RECEIVER_ID": userID}).
		Where(sq.Eq{"CHANNEL": "in-app"}).
		OrderBy("CREATED_AT DESC").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := nr.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()
	var notificationList []*domain.Notification
	for rows.Next() {
		var notify domain.Notification

		err := rows.Scan(
			&notify.ID,
			&notify.Title,
			&notify.Subtitle,
			&notify.Status,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		notificationList = append(notificationList, &notify)
	}
	return notificationList, nil

}
func (nr *NotificationRepository) GetNotificationsForAdmin(ctx context.Context) ([]*domain.Notification, error) {

	query, args, err := sq.
		Select("ID", "TITLE", "SUBTITLE", "STATUS").
		From("NOTIFICATIONS").
		Where(sq.Eq{"CHANNEL": "in-app"}).
		Where(sq.Expr("(RECEIVER ->> 'role') = ?", "ROLE_ADMIN")).
		OrderBy("CREATED_AT DESC").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	rows, err := nr.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var notificationList []*domain.Notification

	for rows.Next() {
		var notify domain.Notification

		err := rows.Scan(
			&notify.ID,
			&notify.Title,
			&notify.Subtitle,
			&notify.Status,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		notificationList = append(notificationList, &notify)
	}

	return notificationList, nil
}

func (nr *NotificationRepository) MarkAsRead(ctx context.Context, id uuid.UUID) error {

	query, args, err := sq.
		Update("NOTIFICATIONS").
		Set("status", "read").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}
	_, err = nr.db.Exec(ctx, query, args...)

	if err != nil {
		return err
	}
	return nil

}
func (nr *NotificationRepository) MarkAllNotificationAsRead(ctx context.Context, userID uuid.UUID) error {

	query, args, err := sq.
		Update("NOTIFICATIONS").
		Set("status", "read").
		Where(sq.Eq{"RECEIVER_ID": userID}).
		Where(sq.Eq{"CHANNEL": "in-app"}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}
	_, err = nr.db.Exec(ctx, query, args...)

	if err != nil {
		return err
	}
	return nil

}
func (nr *NotificationRepository) DeleteNotificationById(ctx context.Context, id uuid.UUID) error {

	query, args, err := sq.
		Delete("NOTIFICATIONS").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}
	_, err = nr.db.Exec(ctx, query, args...)

	if err != nil {
		return err
	}
	return nil

}
