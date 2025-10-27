package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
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

func (r *RatingsRepository) CreateCourseRating(ctx context.Context, rating *domain.CourseRatings) (*domain.CourseRatings, error) {
	query, args, err := sq.
		Insert("course_rating").
		Columns("user_id", "course_id").
		Values(rating.UserID, rating.CourseID).
		Suffix("RETURNING id, user_id, course_id, rating_token").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&rating.ID,
		&rating.UserID,
		&rating.CourseID,
		&rating.RatingToken,
	)
	if err != nil {
		return nil, err
	}
	return rating, nil
}
func (r *RatingsRepository) CreateInstructorRating(ctx context.Context, rating *domain.InstructorRating) (*domain.InstructorRating, error) {
	query, args, err := sq.
		Insert("instructor_rating").
		Columns("instructor_id", "student_id", "rating_token").
		Values(rating.InstructorID, rating.StudentID, rating.RatingToken).
		Suffix("RETURNING id, instructor_id, student_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&rating.InstructorID,
		&rating.StudentID,
		&rating.RatingToken,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to execute insert: %w", err)
	}

	return rating, nil
}

func (r *RatingsRepository) UpdateCourseRating(ctx context.Context, rating *domain.CourseRatings) error {
	query, args, err := sq.
		Update("course_rating").
		Set("content_quality", rating.ContentQuality).
		Set("course_difficulty", rating.CourseDifficulty).
		Set("practical_value", rating.PracticalValue).
		Set("course_organization", rating.CourseOrganization).
		Set("value_for_money", rating.ValueForMoney).
		Set("overall", rating.Overall).
		Set("course_comment", rating.CourseComment).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"rating_token": rating.RatingToken}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	return err
}
func (r *RatingsRepository) GetCourseIDFromCourseRatingToken(ctx context.Context, token uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Select("course_id").
		From("course_rating").
		Where(sq.Eq{"rating_token": token}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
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

func (r *RatingsRepository) DeleteCourseRatingToken(ctx context.Context, token uuid.UUID) error {
	query, args, err := sq.
		Update("course_rating").
		Set("rating_token", nil).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"rating_token": token}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = r.DB.Exec(ctx, query, args...)
	return err
}

func (r *RatingsRepository) IsCourseRatingTokenValid(ctx context.Context, token uuid.UUID) (bool, error) {
	query, args, err := sq.
		Select("1").
		From("course_rating").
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
func (r *RatingsRepository) IsInstructorRatingTokenValid(ctx context.Context, token uuid.UUID) (bool, error) {
	query, args, err := sq.
		Select("1").
		From("instructor_rating").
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
func (r *RatingsRepository) GetCourseRatingByTokenIfValid(ctx context.Context, token uuid.UUID) (*domain.CourseRatings, bool, error) {
	query, args, err := sq.
		Select("course_id").
		From("course_rating").
		Where(sq.Eq{"rating_token": token}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, false, fmt.Errorf("failed to build SQL: %w", err)
	}

	var rating domain.CourseRatings
	err = r.DB.QueryRow(ctx, query, args...).Scan(&rating.CourseID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("failed to execute query: %w", err)
	}
	return &rating, true, nil
}
func (r *RatingsRepository) UpdateInstructorRating(ctx context.Context, rating *domain.InstructorRating) error {
	queryBuilder := sq.Update("instructor_rating").
		Set("teaching_quality", rating.TeachingQuality).
		Set("engagement", rating.Engagement).
		Set("responsiveness", rating.Responsiveness).
		Set("support", rating.Support).
		Set("communication", rating.Communication).
		Set("overall", rating.Overall).
		Set("instructor_comment", rating.InstructorComment).
		Set("updated_at", time.Now()).
		Where(squirrel.Eq{"rating_token": rating.RatingToken}).
		PlaceholderFormat(squirrel.Dollar)

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build update instructor rating query: %w", err)
	}

	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update instructor rating: %w", err)
	}

	return nil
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
func (r *RatingsRepository) DeleteInstructorRatingsToken(ctx context.Context, rating uuid.UUID) error {
	query, args, err := sq.
		Update("instructor_rating").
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
			course_rating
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
func (r *RatingsRepository) GetInstructorRating(ctx context.Context) ([]*domain.AvgInstructorRating, error) {
	query := `
			SELECT
			instructor_id,
			ROUND(AVG(overall)::numeric, 2) AS avg_instructor_rating
		FROM
			instructor_rating
		GROUP BY
			instructor_id

	`

	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch course ratings: %w", err)
	}
	defer rows.Close()

	var ratings []*domain.AvgInstructorRating

	for rows.Next() {
		var rating domain.AvgInstructorRating
		if err := rows.Scan(&rating.InstructorID,
			&rating.AvgInstructorRating); err != nil {
			return nil, fmt.Errorf("failed to scan course rating: %w", err)
		}
		ratings = append(ratings, &rating)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return ratings, nil
}
func (r *RatingsRepository) GetCourseInfoFromCourseRatingToken(ctx context.Context, token uuid.UUID) (*domain.CourseInfo, error) {
	query, args, err := sq.
		Select("C.TITLE", "P.FIRSTNAME", "P.LASTNAME").
		From("COURSES C").
		LeftJoin("PROFILE P ON P.USER_ID = C.CREATED_BY").
		LeftJoin("COURSE_RATING CR ON CR.COURSE_ID = C.ID").
		Where(sq.Eq{"CR.RATING_TOKEN": token}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var courseInfo domain.CourseInfo
	err = r.DB.QueryRow(ctx, query, args...).Scan(&courseInfo.CourseTitle,
		&courseInfo.InstructorFirstName,
		&courseInfo.InstructorLastName)
	if err != nil {
		return nil, err
	}
	return &courseInfo, nil
}
