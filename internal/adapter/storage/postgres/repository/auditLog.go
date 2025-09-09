package repository

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type AuditRepository struct {
	DB *postgres.DB
}

func NewAuditRepository(db *postgres.DB) *AuditRepository {
	return &AuditRepository{DB: db}
}

func (r *AuditRepository) CreateAudit(ctx context.Context, audit domain.AuditLog) error {
	query := sq.Insert("audit_logs").
		Columns(
			"id",
			"actor_id",
			"actor_role",
			"entity_type",
			"entity_id",
			"action",
			"diff_json",
			"ip_address",
			"user_agent",
			"occurred_at",
		).
		Values(
			audit.Id,
			audit.ActorId,
			audit.ActorRole,
			audit.EntityType,
			audit.EntityId,
			audit.Action,
			audit.DiffJson,
			audit.IpAddress,
			audit.UserAgent,
			audit.OccurredAt,
		).
		PlaceholderFormat(sq.Dollar)

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, sqlStr, args...)
	return err
}
