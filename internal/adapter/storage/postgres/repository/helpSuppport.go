package repository

import (
	"context"
	"database/sql"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type HelpSupportRepository struct {
	DB *postgres.DB
}

func NewHelpSupportRepository(db *postgres.DB) *HelpSupportRepository {
	return &HelpSupportRepository{DB: db}
}

func (r *HelpSupportRepository) CreateHelpTicket(ctx context.Context, req *domain.HelpSupportRequest) (*domain.HelpSupportRequest, error) {

	query, args, err := sq.
		Insert("help_support_requests").
		Columns("full_name", "email", "phone_number", "department", "subject", "message").
		Values(req.FullName, req.Email, req.PhoneNumber, req.Department, req.Subject, req.Message).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	execErr := r.DB.QueryRow(ctx, query, args...).Scan(&req.ID)
	if execErr != nil {
		return nil, execErr
	}

	return req, nil
}

func (r *HelpSupportRepository) UpdateRequest(ctx context.Context, up domain.UpdateHelpAndSupport) error {

	builder := sq.
		Update("help_support_requests").
		Set("status", up.Status).
		Set("updated_at", time.Now()).
		Set("updated_by", up.UpdatedBy)

	if up.Reply != "" {
		builder = builder.Set("reply", up.Reply)
	}

	if up.Note != nil {
		builder = builder.Set("note", up.Note)
	}

	query, args, err := builder.
		Where(sq.Eq{"id": up.ID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, execErr := r.DB.Exec(ctx, query, args...)
	return execErr
}
func (r *HelpSupportRepository) ListSupportRequest(ctx context.Context) ([]*domain.HelpSupportRequest, error) {

	query, args, err := sq.
		Select("id", "full_name", "email", "phone_number", "department", "subject", "status", "created_at").
		From("help_support_requests").
		OrderBy("created_at DESC").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := r.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*domain.HelpSupportRequest

	for rows.Next() {
		var resp domain.HelpSupportRequest
		err = rows.Scan(
			&resp.ID,
			&resp.FullName,
			&resp.Email,
			&resp.PhoneNumber,
			&resp.Department,
			&resp.Subject,
			&resp.Status,
			&resp.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		results = append(results, &resp)
	}

	return results, nil
}
func (r *HelpSupportRepository) SupportRequestByID(ctx context.Context, id uuid.UUID) (*domain.HelpSupportRequest, error) {

	var note sql.NullString
	query, args, err := sq.
		Select("id", "full_name", "email", "phone_number", "department", "message", "subject", "status", "created_at", "updated_at", "note").
		From("help_support_requests").
		Where(sq.Eq{"id": id}).
		OrderBy("created_at DESC").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	var resp domain.HelpSupportRequest

	err = r.DB.QueryRow(ctx, query, args...).Scan(&resp.ID,
		&resp.FullName,
		&resp.Email,
		&resp.PhoneNumber,
		&resp.Department,
		&resp.Message,
		&resp.Subject,
		&resp.Status,
		&resp.CreatedAt,
		&resp.UpdatedAt,
		&note)
	if note.Valid {
		resp.Note = note.String
	}
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
