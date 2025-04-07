package repository

import (
	"context"

	"github.com/Masterminds/squirrel"

	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type RoleRepository struct {
	DB *postgres.DB
}

func NewRoleRepository(db *postgres.DB) *RoleRepository {
	return &RoleRepository{DB: db}
}

func (r *RoleRepository) Role(ctx context.Context, role *domain.Role) (*domain.Role, error) {
	// Use squirrel to build the query
	query, args, err := squirrel.
		Insert("role").
		Columns("id", "role_type", "created_at", "updated_at").
		Values(role.ID, role.RoleType, role.CreatedAt, role.UpdatedAt).
		Suffix("Returning id,role_type,created_at,updated_at").
		PlaceholderFormat(squirrel.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	// Execute the query
	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&role.ID,
		&role.RoleType,
		&role.CreatedAt,
		&role.UpdatedAt,
	)
	return role, err
}
