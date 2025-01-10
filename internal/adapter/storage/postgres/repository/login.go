package repository

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"

	"main.go/internal/adapter/storage/postgres"
)

type LoginRepository struct {
	DB *postgres.DB
}

func NewLoginrepository(db *postgres.DB) *LoginRepository {
	return &LoginRepository{DB: db}
}

func (r *LoginRepository) GetEmailandPassword(ctx context.Context, email string) (string, string, error) {
	query, args, err := squirrel.
		Select("username", "password").
		From("\"users\"").
		Where(squirrel.Eq{"username": email}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()

	if err != nil {
		return "", "", err
	}

	var receviedEmail string
	var receivedPassword string
	err = r.DB.QueryRow(ctx, query, args...).Scan(&receviedEmail, &receivedPassword)
	return receviedEmail, receivedPassword, err

}

func (r *LoginRepository) GetUser(ctx context.Context, email string) (string, string, uuid.UUID, error) {
	query, args, err := squirrel.
		Select("firstname", "lastname", "email", "user_id").
		From("profile").
		Where(squirrel.Eq{"email": email}).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	if err != nil {
		return "", "", uuid.Nil, err
	}
	var firstname string
	var lastname string
	var mail string
	var user_id uuid.UUID
	err = r.DB.QueryRow(ctx, query, args...).Scan(&firstname, &lastname, &mail, &user_id)
	return firstname, lastname, user_id, err
}

func (r *LoginRepository) GetUserId(ctx context.Context, email string) (uuid.UUID, error) {

	query, args, err := squirrel.
		Select("user_id").From("profile").Where(squirrel.Eq{"email": email}).PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return uuid.Nil, err
	}
	var userID uuid.UUID
	err = r.DB.QueryRow(ctx, query, args...).Scan(&userID)
	return userID, err
}
