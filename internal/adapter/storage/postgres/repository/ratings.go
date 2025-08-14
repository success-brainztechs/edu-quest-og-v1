package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type RatingsRepository struct {
	DB *postgres.DB
}

func NewRatingsRepository(db *postgres.DB) *RatingsRepository {
	return &RatingsRepository{DB: db}
}
func (r *RatingsRepository) CreateRatings(ctx context.Context, ratings *domain.Rating) (*domain.Rating, error) {
	query, args, err := sq.
		Insert("ratings").
		Columns("user_id", "course_id", "rating_token").
		Values(ratings.UserID, ratings.CourseID, ratings.RatingToken).
		Suffix("RETURNING id, user_id, course_id, rating_token").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&ratings.ID,
		&ratings.UserID,
		&ratings.CourseID,
		&ratings.RatingToken,
	)
	if err != nil {

		return nil, err
	}
	return ratings, nil
}

func (r *RatingsRepository) UpdateRatings(ctx context.Context, ratings *domain.Rating) error {
	query, args, err := sq.
		Update("ratings").
		Set("clarity", ratings.Clarity).
		Set("engagement", ratings.Engagement).
		Set("teaching_style", ratings.TeachingStyle).
		Set("usefulness", ratings.Usefulness).
		Set("value_for_money", ratings.ValueForMoney).
		Set("comment", ratings.Comment).
		Set("overall", ratings.Overall).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"rating_token": ratings.RatingToken}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return err
}

func (r *RatingsRepository) GetCourseIDFromRatingToken(ctx context.Context, ratingToken uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Select("course_id").
		From("ratings").
		Where(sq.Eq{"rating_token": ratingToken}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	fmt.Println("sql query", query)
	fmt.Println("args", args)
	if err != nil {
		return uuid.Nil, err
	}
	var courseID uuid.UUID
	err = r.DB.QueryRow(ctx, query, args...).Scan(&courseID)
	if err != nil {

		return uuid.Nil, err
	}
	return courseID, nil

}

func (r *RatingsRepository) DeleteRatingsToken(ctx context.Context, rating uuid.UUID) error {
	query, args, err := sq.
		Update("ratings").
		Set("rating_token", nil).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"rating_token": rating}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	return err
}
func (r *RatingsRepository) IsRatingTokenValid(ctx context.Context, token uuid.UUID) (bool, error) {
	query, args, err := sq.
		Select("1").
		From("ratings").
		Where(sq.Eq{"rating_token": token}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return false, fmt.Errorf("failed to build SQL: %w", err)
	}

	var exists int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("failed to execute query: %w", err)
	}

	return true, nil
}

func (r *RatingsRepository) GetRatingByTokenIfValid(ctx context.Context, token uuid.UUID) (*domain.Rating, bool, error) {
	query, args, err := sq.
		Select("course_id").
		From("ratings").
		Where(sq.Eq{"rating_token": token}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, false, fmt.Errorf("failed to build SQL: %w", err)
	}

	var rating domain.Rating
	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&rating.CourseID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("failed to execute query: %w", err)
	}

	return &rating, true, nil
}

func (r *RatingsRepository) GetCourseRating(ctx context.Context) ([]*domain.CourseRating, error) {
	query := `
		SELECT
			course_id,
			ROUND(AVG(overall)::numeric, 2) AS avg_course_rating
		FROM
			ratings
		GROUP BY
			course_id
	`

	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch course ratings: %w", err)
	}
	defer rows.Close()

	var ratings []*domain.CourseRating

	for rows.Next() {
		var rating domain.CourseRating
		if err := rows.Scan(&rating.CourseID, &rating.AvgCourseRating); err != nil {
			return nil, fmt.Errorf("failed to scan course rating: %w", err)
		}
		ratings = append(ratings, &rating)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return ratings, nil
}
