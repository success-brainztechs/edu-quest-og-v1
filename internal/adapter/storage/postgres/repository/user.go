package repository

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"main.go/internal/adapter/storage/postgres"
)

type UserRepository struct {
	DB *postgres.DB
}

func NewUserRepository(db *postgres.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) GetRoleIDByRoleType(ctx context.Context, roleType string) (uuid.UUID, error) {
	query, args, err := sq.
		Select("id").
		From("role").
		Where(sq.Eq{"role_type": roleType}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return uuid.Nil, err
	}

	var roleID uuid.UUID
	err = r.DB.QueryRow(ctx, query, args...).Scan(&roleID)
	return roleID, err
}

func (r *UserRepository) InsertUser(ctx context.Context, tx pgx.Tx, userID uuid.UUID, email, password string, roleID uuid.UUID, createdAt, updatedAt time.Time) error {
	query, args, err := sq.
		Insert("\"users\"").
		Columns("id", "username", "password", "role_id", "created_at", "updated_at").
		Values(userID, email, password, roleID, createdAt, updatedAt).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, query, args...)
	return err
}

func (r *UserRepository) InsertProfile(ctx context.Context, tx pgx.Tx, profileID uuid.UUID, firstName, middleName, lastName, email string, userID uuid.UUID, createdAt, updatedAt time.Time) error {
	query, args, err := sq.
		Insert("profile").
		Columns("id", "firstname", "middlename", "lastname", "email", "user_id", "created_at", "updated_at").
		Values(profileID, firstName, middleName, lastName, email, userID, createdAt, updatedAt).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, query, args...)
	return err
}
