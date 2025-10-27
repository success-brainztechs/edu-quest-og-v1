package repository

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type ProfileProgressTrackingRepository struct {
	DB *postgres.DB
}

func NewProfileProgressTrackingRepository(db *postgres.DB) *ProfileProgressTrackingRepository {
	return &ProfileProgressTrackingRepository{DB: db}
}

func (r *ProfileProgressTrackingRepository) InsertInstructorProfileProgress(ctx context.Context, profileProgress *domain.InstructorProfileProgress) (*domain.InstructorProfileProgress, error) {
	query, args, err := sq.
		Insert("instructor_profile_progress").
		Columns("profile_id", "feature", "step").
		Values(profileProgress.ProfileId, profileProgress.Feature, profileProgress.Step).
		Suffix("RETURNING id, profile_id, feature, step, created_at, updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err

	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&profileProgress.Id,
		&profileProgress.ProfileId,
		&profileProgress.Feature,
		&profileProgress.Step,
		&profileProgress.CreatedAt,
		&profileProgress.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return profileProgress, nil
}

func (r *ProfileProgressTrackingRepository) GetInstructorProfileProgress(ctx context.Context, profileId uuid.UUID) (*domain.InstructorProfileProgress, error) {
	var profileProgress domain.InstructorProfileProgress

	query, args, err := sq.
		Select("id, feature, step").
		From("instructor_profile_progress ip").
		Where(sq.Eq{"profile_id": profileId}).
		Where("ip.deleted_at IS NULL").
		OrderBy("updated_at DESC"). // corrected to DESC
		Limit(1).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&profileProgress.Id,
		&profileProgress.Feature,
		&profileProgress.Step,
	)
	if err != nil {
		return nil, nil
	}

	return &profileProgress, nil
}
