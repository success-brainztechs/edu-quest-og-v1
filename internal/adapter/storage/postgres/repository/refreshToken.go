package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type RefreshTokenRepository struct {
	DB *postgres.DB
}

func NewRefreshTokenRepository(db *postgres.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{DB: db}
}
func (r *RefreshTokenRepository) StoreRefreshToken(ctx context.Context, data *domain.RefreshToken) (*domain.RefreshToken, error) {
	query, args, err := sq.
		Insert("refresh_tokens").
		Columns("user_id", "token_hash", "expires_at", "revoked_at", "session_id").
		Values(data.UserID, data.Token, data.ExpiresAt, data.RevokedAt, data.SessionID).
		Suffix("RETURNING token_hash,expires_at,session_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var result domain.RefreshToken

	err = r.DB.QueryRow(ctx, query, args...).Scan(&result.Token,
		&result.ExpiresAt, &data.SessionID)

	if err != nil {
		return nil, err
	}

	return &result, nil
}
func (r *RefreshTokenRepository) FindByTokenHash(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	query, args, err := sq.
		Select("id", "user_id", "token_hash", "expires_at", "revoked_at", "session_id").
		From("refresh_tokens").
		Where(sq.Eq{"token_hash": tokenHash}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var rt domain.RefreshToken
	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&rt.ID,
		&rt.UserID,
		&rt.Token,
		&rt.ExpiresAt,
		&rt.RevokedAt,
		&rt.SessionID,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("refresh token not found")
		}
		return nil, err
	}

	return &rt, nil
}

func (r *RefreshTokenRepository) FindActiveByUserID(ctx context.Context, userID uuid.UUID) (*domain.RefreshToken, error) {

	query, args, err := sq.
		Select("id", "user_id", "token_hash", "expires_at", "revoked_at").
		From("refresh_tokens").
		Where(sq.Eq{
			"session":    userID,
			"revoked_at": nil,
		}).
		Where("expires_at > ?", time.Now()).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var rt domain.RefreshToken
	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&rt.ID,
		&rt.UserID,
		&rt.Token,
		&rt.ExpiresAt,
		&rt.RevokedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &rt, nil
}

func (r *RefreshTokenRepository) FindTokenHashBySessionID(ctx context.Context, sessionID uuid.UUID) (*domain.RefreshToken, error) {

	query, args, err := sq.
		Select("id", "user_id", "token_hash", "expires_at", "revoked_at").
		From("refresh_tokens").
		Where(sq.Eq{
			"session_id": sessionID,
			"revoked_at": nil,
		}).
		Where("expires_at > ?", time.Now()).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var rt domain.RefreshToken
	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&rt.ID,
		&rt.UserID,
		&rt.Token,
		&rt.ExpiresAt,
		&rt.RevokedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &rt, nil
}
func (r *RefreshTokenRepository) RevokeToken(ctx context.Context, id uuid.UUID) error {

	query, args, err := sq.
		Update("refresh_tokens").
		Set("revoked_at", time.Now()).
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	return err
}
func (r *RefreshTokenRepository) DeleteRefreshToken(ctx context.Context, id uuid.UUID) error {

	query, args, err := sq.
		Delete("refresh_tokens").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	return err
}

func (r *RefreshTokenRepository) DeleteRefreshTokenBySessionID(ctx context.Context, id uuid.UUID) error {

	query, args, err := sq.
		Delete("refresh_tokens").
		Where(sq.Eq{"session_id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	return err
}
