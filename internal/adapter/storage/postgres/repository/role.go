package repository

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"

	"main.go/internal/adapter/storage/postgres"
)

type RoleRepository struct {
	DB *postgres.DB
}

func NewRoleRepository(db *postgres.DB) *RoleRepository {
	return &RoleRepository{DB: db}
}

func (r *RoleRepository) CreateRole(ctx context.Context, roleID uuid.UUID, roleType string, createdAt, updatedAt time.Time) error {
	// Use squirrel to build the query
	query, args, err := squirrel.
		Insert("role").
		Columns("id", "role_type", "created_at", "updated_at").
		Values(roleID, roleType, createdAt, updatedAt).
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	// Execute the query
	_, err = r.DB.Exec(ctx, query, args...)
	return err
}
