package repository

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type LoginTrackingRepository struct {
	DB *postgres.DB
}

func NewLoginTrackingRepository(db *postgres.DB) *LoginTrackingRepository {
	return &LoginTrackingRepository{
		DB: db,
	}
}
func (r *LoginTrackingRepository) InsertLogin(ctx context.Context, record *domain.LoginTracking) error {
	query, args, err := sq.Insert("login_tracking").
		Columns("user_id", "login_at", "ip_address", "user_agent", "method", "success").
		Values(record.UserID, time.Now(), record.IPAddress, record.UserAgent, record.Method, record.Success).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	return err
}
