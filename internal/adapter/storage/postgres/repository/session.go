package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type SessionRepostory struct {
	DB *postgres.DB
}

func NewSessionRepository(db *postgres.DB) *SessionRepostory {
	return &SessionRepostory{DB: db}
}

// func (r *SessionRepostory) GetInstructor(ctx context.Context) ([]*domain.InstructorProfile, error) {

// 	query := sq.
// 		Select(
// 			"IP.PROFILE_ID",
// 			"IP.INSTRUCTOR_RATING",
// 			"IP.YEARS_OF_EXPERIENCE",
// 			"IP.INTRODUCTION_VIDEO_URL",
// 			"P.PROFILE_PIC",
// 			"P.FIRSTNAME",
// 			"P.LASTNAME",
// 			"P.BIO",
// 			"P.COUNTRY",
// 			"COALESCE(ARRAY_REMOVE(ARRAY_AGG(DISTINCT L.NAME), NULL), '{}') AS languages",
// 			"COALESCE(ARRAY_REMOVE(ARRAY_AGG(DISTINCT CAT.NAME), NULL), '{}') AS categories",
// 			"A.AVAILABILITY_DATA",
// 			"PR.HOURLY_BASE_RATE",
// 		).
// 		From("INSTRUCTOR_PROFILE IP").
// 		LeftJoin("PROFILE P ON IP.PROFILE_ID = P.ID").
// 		LeftJoin("INSTRUCTOR_LANGUAGES IL ON IL.INSTRUCTOR_PROFILE_ID = IP.ID").
// 		LeftJoin("AVAILABILITY A ON A.INSTRUCTOR_PROFILE_ID = IP.ID").
// 		LeftJoin("INSTRUCTOR_COURSE_CATEGORIES ICC ON ICC.INSTRUCTOR_PROFILE_ID = IP.ID").
// 		LeftJoin("PRICING PR ON PR.INSTRUCTOR_PROFILE_ID = IP.ID").
// 		LeftJoin("LANGUAGE L ON L.ID = IL.LANGUAGE_ID").
// 		LeftJoin("COURSE_CATEGORY CAT ON CAT.ID = ICC.COURSE_CATEGORY_ID").
// 		GroupBy(
// 			"IP.PROFILE_ID",
// 			"IP.INSTRUCTOR_RATING",
// 			"IP.YEARS_OF_EXPERIENCE",
// 			"IP.INTRODUCTION_VIDEO_URL",
// 			"P.PROFILE_PIC",
// 			"P.FIRSTNAME",
// 			"P.LASTNAME",
// 			"P.BIO",
// 			"P.COUNTRY",
// 			"A.AVAILABILITY_DATA",
// 			"PR.HOURLY_BASE_RATE",
// 		).
// 		PlaceholderFormat(sq.Dollar)

// 	sqlStr, args, err := query.ToSql()
// 	if err != nil {
// 		return nil, err
// 	}
// 	fmt.Println(sqlStr)
// 	rows, err := r.DB.Query(ctx, sqlStr, args...)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer rows.Close()

// 	var instructors []*domain.InstructorProfile
// 	for rows.Next() {
// 		var resp domain.InstructorProfile
// 		var instructorRating sql.NullFloat64
// 		var hourlyBaseRate sql.NullFloat64
// 		var languages []string
// 		var categories []string
// 		var availabilityRaw []byte // scan JSON into this

// 		err := rows.Scan(
// 			&resp.ProfileID,
// 			&instructorRating,
// 			&resp.YearsOfExperience,
// 			&resp.InstructorVideoUrl,
// 			&resp.ProfilePic,
// 			&resp.InstructorFirstName,
// 			&resp.InstructorLastName,
// 			&resp.Bio,
// 			&resp.Location,
// 			pq.Array(&languages),
// 			pq.Array(&categories),
// 			&availabilityRaw,
// 			&resp.HourlyBaseRate,
// 		)
// 		if err != nil {
// 			return nil, fmt.Errorf("failed to scan row: %w", err)
// 		}

// 		if instructorRating.Valid {
// 			resp.InstructorRating = instructorRating.Float64
// 		}
// 		if hourlyBaseRate.Valid {
// 			resp.HourlyBaseRate = hourlyBaseRate.Float64
// 		}

// 		// Parse JSON availability if not null
// 		if len(availabilityRaw) > 0 {
// 			if err := json.Unmarshal(availabilityRaw, &resp.Availability); err != nil {
// 				return nil, fmt.Errorf("failed to unmarshal availability: %w", err)
// 			}
// 		}

// 		// Assign scanned slices
// 		resp.Languages = languages
// 		resp.Categories = categories

// 		instructors = append(instructors, &resp)
// 	}

// 	if err := rows.Err(); err != nil {
// 		return nil, fmt.Errorf("row iteration error: %w", err)
// 	}

// 	return instructors, nil
// }

func (r *SessionRepostory) GetInstructors(ctx context.Context) ([]domain.InstructorProfile, error) {
	query, args, err := sq.
		Select(
			"IP.PROFILE_ID",
			"IP.INSTRUCTOR_RATING",
			"IP.YEARS_OF_EXPERIENCE",
			"IP.INTRODUCTION_VIDEO_URL",
			"P.PROFILE_PIC",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.BIO",
			"P.COUNTRY",
			"CASE WHEN COUNT(L.NAME) = 0 THEN '{}' ELSE ARRAY_TO_STRING(ARRAY_REMOVE(ARRAY_AGG(DISTINCT L.NAME), NULL), ',') END AS languages",
			"CASE WHEN COUNT(CAT.NAME) = 0 THEN '{}' ELSE ARRAY_TO_STRING(ARRAY_REMOVE(ARRAY_AGG(DISTINCT CAT.NAME), NULL), ',') END AS categories",
			"A.AVAILABILITY_DATA",
			"PR.HOURLY_BASE_RATE",
		).
		From("INSTRUCTOR_PROFILE IP").
		LeftJoin("PROFILE P ON IP.PROFILE_ID = P.ID").
		LeftJoin("INSTRUCTOR_LANGUAGES IL ON IL.INSTRUCTOR_PROFILE_ID = IP.ID").
		LeftJoin("AVAILABILITY A ON A.INSTRUCTOR_PROFILE_ID = IP.ID").
		LeftJoin("INSTRUCTOR_COURSE_CATEGORIES ICC ON ICC.INSTRUCTOR_PROFILE_ID = IP.ID").
		LeftJoin("PRICING PR ON PR.INSTRUCTOR_PROFILE_ID = IP.ID").
		LeftJoin("LANGUAGE L ON L.ID = IL.LANGUAGE_ID").
		LeftJoin("COURSE_CATEGORY CAT ON CAT.ID = ICC.COURSE_CATEGORY_ID").
		GroupBy(
			"IP.PROFILE_ID",
			"IP.INSTRUCTOR_RATING",
			"IP.YEARS_OF_EXPERIENCE",
			"IP.INTRODUCTION_VIDEO_URL",
			"P.PROFILE_PIC",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.BIO",
			"P.COUNTRY",
			"A.AVAILABILITY_DATA",
			"PR.HOURLY_BASE_RATE",
		).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build SQL: %w", err)
	}

	rows, err := r.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var instructors []domain.InstructorProfile

	for rows.Next() {
		var instructor domain.InstructorProfile
		var languagesStr sql.NullString
		var categoriesStr sql.NullString
		var rating sql.NullFloat64
		var hourlyRate sql.NullFloat64
		var availabilityRaw sql.NullString

		err = rows.Scan(
			&instructor.ProfileID,
			&rating,
			&instructor.YearsOfExperience,
			&instructor.InstructorVideoUrl,
			&instructor.ProfilePic,
			&instructor.InstructorFirstName,
			&instructor.InstructorLastName,
			&instructor.Bio,
			&instructor.Location,
			&languagesStr,
			&categoriesStr,
			&availabilityRaw,
			&hourlyRate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		if rating.Valid {
			instructor.InstructorRating = rating.Float64
		}

		if hourlyRate.Valid {
			instructor.HourlyBaseRate = hourlyRate.Float64
		}
		if languagesStr.Valid && languagesStr.String != "" {
			instructor.Languages = strings.Split(languagesStr.String, ",")
		} else {
			instructor.Languages = []string{}
		}

		if categoriesStr.Valid && categoriesStr.String != "" {
			instructor.Categories = strings.Split(categoriesStr.String, ",")
		} else {
			instructor.Categories = []string{}
		}

		// Fix the JSON unmarshaling
		if availabilityRaw.Valid && availabilityRaw.String != "" {
			if err := json.Unmarshal([]byte(availabilityRaw.String), &instructor.Availability); err != nil {
				return nil, fmt.Errorf("failed to unmarshal availability JSON: %w", err)
			}
		} else {
			instructor.Availability = []domain.AvailabilityPerDay{}
		}

		instructors = append(instructors, instructor)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return instructors, nil
}
func (r *SessionRepostory) GetInstructorsBYProfileID(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfile, error) {
	query, args, err := sq.
		Select(
			"IP.PROFILE_ID",
			"IP.INSTRUCTOR_RATING",
			"IP.YEARS_OF_EXPERIENCE",
			"IP.INTRODUCTION_VIDEO_URL",
			"P.PROFILE_PIC",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.BIO",
			"P.COUNTRY",
			"CASE WHEN COUNT(L.NAME) = 0 THEN '{}' ELSE ARRAY_TO_STRING(ARRAY_REMOVE(ARRAY_AGG(DISTINCT L.NAME), NULL), ',') END AS languages",
			"CASE WHEN COUNT(CAT.NAME) = 0 THEN '{}' ELSE ARRAY_TO_STRING(ARRAY_REMOVE(ARRAY_AGG(DISTINCT CAT.NAME), NULL), ',') END AS categories",
			"A.AVAILABILITY_DATA",
			"PR.HOURLY_BASE_RATE",
		).
		From("INSTRUCTOR_PROFILE IP").
		LeftJoin("PROFILE P ON IP.PROFILE_ID = P.ID").
		LeftJoin("INSTRUCTOR_LANGUAGES IL ON IL.INSTRUCTOR_PROFILE_ID = IP.ID").
		LeftJoin("AVAILABILITY A ON A.INSTRUCTOR_PROFILE_ID = IP.ID").
		LeftJoin("INSTRUCTOR_COURSE_CATEGORIES ICC ON ICC.INSTRUCTOR_PROFILE_ID = IP.ID").
		LeftJoin("PRICING PR ON PR.INSTRUCTOR_PROFILE_ID = IP.ID").
		LeftJoin("LANGUAGE L ON L.ID = IL.LANGUAGE_ID").
		LeftJoin("COURSE_CATEGORY CAT ON CAT.ID = ICC.COURSE_CATEGORY_ID").
		Where(sq.Eq{"IP.PROFILE_ID": profileID}).
		GroupBy(
			"IP.PROFILE_ID",
			"IP.INSTRUCTOR_RATING",
			"IP.YEARS_OF_EXPERIENCE",
			"IP.INTRODUCTION_VIDEO_URL",
			"P.PROFILE_PIC",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.BIO",
			"P.COUNTRY",
			"A.AVAILABILITY_DATA",
			"PR.HOURLY_BASE_RATE",
		).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build SQL: %w", err)
	}

	var instructor domain.InstructorProfile
	var languagesStr sql.NullString
	var categoriesStr sql.NullString
	var rating sql.NullFloat64
	var hourlyRate sql.NullFloat64
	var availabilityRaw sql.NullString

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&instructor.ProfileID,
		&rating,
		&instructor.YearsOfExperience,
		&instructor.InstructorVideoUrl,
		&instructor.ProfilePic,
		&instructor.InstructorFirstName,
		&instructor.InstructorLastName,
		&instructor.Bio,
		&instructor.Location,
		&languagesStr,
		&categoriesStr,
		&availabilityRaw,
		&hourlyRate,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("instructor with profile ID %s not found", profileID.String())
		}
		return nil, fmt.Errorf("failed to scan row: %w", err)
	}

	if rating.Valid {
		instructor.InstructorRating = rating.Float64
	}

	if hourlyRate.Valid {
		instructor.HourlyBaseRate = hourlyRate.Float64
	}

	if languagesStr.Valid && languagesStr.String != "" && languagesStr.String != "{}" {
		instructor.Languages = strings.Split(languagesStr.String, ",")
	} else {
		instructor.Languages = []string{}
	}

	if categoriesStr.Valid && categoriesStr.String != "" && categoriesStr.String != "{}" {
		instructor.Categories = strings.Split(categoriesStr.String, ",")
	} else {
		instructor.Categories = []string{}
	}

	if availabilityRaw.Valid && availabilityRaw.String != "" {
		if err := json.Unmarshal([]byte(availabilityRaw.String), &instructor.Availability); err != nil {
			return nil, fmt.Errorf("failed to unmarshal availability JSON: %w", err)
		}
	} else {
		instructor.Availability = []domain.AvailabilityPerDay{}
	}

	return &instructor, nil
}
