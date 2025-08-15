package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type SessionRepostory struct {
	DB *postgres.DB
}

func NewSessionRepository(db *postgres.DB) *SessionRepostory {
	return &SessionRepostory{DB: db}
}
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
			"PR.HOURLY_BASE_RATE",
		).
		From("INSTRUCTOR_PROFILE IP").
		LeftJoin("PROFILE P ON IP.PROFILE_ID = P.ID").
		LeftJoin("INSTRUCTOR_LANGUAGES IL ON IL.INSTRUCTOR_PROFILE_ID = IP.ID").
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
		var languagesStr, videoURL sql.NullString
		var categoriesStr sql.NullString
		var rating sql.NullFloat64
		var hourlyRate sql.NullFloat64

		err = rows.Scan(
			&instructor.ProfileID,
			&rating,
			&instructor.YearsOfExperience,
			&videoURL,
			&instructor.ProfilePic,
			&instructor.InstructorFirstName,
			&instructor.InstructorLastName,
			&instructor.Bio,
			&instructor.Location,
			&languagesStr,
			&categoriesStr,
			&hourlyRate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		if videoURL.Valid {
			instructor.InstructorVideoUrl = videoURL.String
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

		instructors = append(instructors, instructor)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return instructors, nil
}

func (r *SessionRepostory) GetInstructorProfile(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfileDetails, error) {
	query := `
		SELECT 
			IP.PROFILE_ID, 
			IP.INSTRUCTOR_RATING, 
			IP.YEARS_OF_EXPERIENCE, 
			IP.INTRODUCTION_VIDEO_URL, 
			P.PROFILE_PIC, 
			P.FIRSTNAME, 
			P.LASTNAME, 
			P.BIO, 
			P.COUNTRY, 
			CASE 
				WHEN COUNT(L.NAME) = 0 THEN '{}' 
				ELSE ARRAY_TO_STRING( 
					ARRAY_REMOVE(ARRAY_AGG(DISTINCT L.NAME), NULL), 
					',' 
				) 
			END AS LANGUAGES, 
			CASE 
				WHEN COUNT(CAT.NAME) = 0 THEN '{}' 
				ELSE ARRAY_TO_STRING( 
					ARRAY_REMOVE(ARRAY_AGG(DISTINCT CAT.NAME), NULL), 
					',' 
				) 
			END AS CATEGORIES, 
			A.AVAILABILITY_DATA, 
			CASE 
				WHEN COUNT(C.CERTIFICATE_NAME) = 0 THEN '[]' 
				ELSE JSON_AGG( 
					DISTINCT JSONB_BUILD_OBJECT( 
						'certificate_name', 
						C.CERTIFICATE_NAME, 
						'from_year', 
						C.FROM_YEAR, 
						'to_year', 
						C.TO_YEAR 
					) 
				) 
			END AS CERTIFICATIONS, 
			CASE 
				WHEN COUNT(EDU.DEGREE) = 0 THEN '[]' 
				ELSE JSON_AGG( 
					DISTINCT JSONB_BUILD_OBJECT( 
						'degree', 
						EDU.DEGREE, 
						'university', 
						EDU.UNIVERSITY, 
						'from_year', 
						EDU.FROM_YEAR, 
						'to_year', 
						EDU.TO_YEAR 
					) 
				) 
			END AS EDUCATION, 
			PR.HOURLY_BASE_RATE 
		FROM 
			INSTRUCTOR_PROFILE IP 
			LEFT JOIN PROFILE P ON IP.PROFILE_ID = P.ID 
			LEFT JOIN INSTRUCTOR_LANGUAGES IL ON IL.INSTRUCTOR_PROFILE_ID = IP.ID 
			LEFT JOIN CERTIFICATION C ON C.INSTRUCTOR_PROFILE_ID = IP.ID 
			LEFT JOIN EDUCATION EDU ON EDU.INSTRUCTOR_PROFILE_ID = IP.ID 
			LEFT JOIN AVAILABILITY A ON A.INSTRUCTOR_PROFILE_ID = IP.ID 
			LEFT JOIN INSTRUCTOR_COURSE_CATEGORIES ICC ON ICC.INSTRUCTOR_PROFILE_ID = IP.ID 
			LEFT JOIN PRICING PR ON PR.INSTRUCTOR_PROFILE_ID = IP.ID 
			LEFT JOIN LANGUAGE L ON L.ID = IL.LANGUAGE_ID 
			LEFT JOIN COURSE_CATEGORY CAT ON CAT.ID = ICC.COURSE_CATEGORY_ID 
		WHERE 
			IP.PROFILE_ID = $1 
		GROUP BY 
			IP.PROFILE_ID, 
			IP.INSTRUCTOR_RATING, 
			IP.YEARS_OF_EXPERIENCE, 
			IP.INTRODUCTION_VIDEO_URL, 
			P.PROFILE_PIC, 
			P.FIRSTNAME, 
			P.LASTNAME, 
			P.BIO, 
			P.COUNTRY, 
			A.AVAILABILITY_DATA, 
			PR.HOURLY_BASE_RATE`

	row := r.DB.QueryRow(ctx, query, profileID)

	var profile domain.InstructorProfileDetails
	var languagesStr, categoriesStr string
	var certificationsJSON, educationJSON []byte
	var availabilityRaw sql.NullString
	var introVideoURL, profilePic, bio, country sql.NullString
	var rating sql.NullFloat64
	var hourlyRate sql.NullFloat64

	err := row.Scan(
		&profile.ProfileID,
		&rating,
		&profile.YearsOfExperience,
		&introVideoURL,
		&profilePic,
		&profile.FirstName,
		&profile.LastName,
		&bio,
		&country,
		&languagesStr,
		&categoriesStr,
		&availabilityRaw,
		&certificationsJSON,
		&educationJSON,
		&hourlyRate,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("instructor profile not found for ID: %s", profileID)
		}
		return nil, fmt.Errorf("failed to scan instructor profile: %w", err)
	}

	if rating.Valid {
		profile.InstructorRating = &rating.Float64
	}
	if introVideoURL.Valid {
		profile.InstructorVideoUrl = &introVideoURL.String
	}
	if profilePic.Valid {
		profile.ProfilePicture = &profilePic.String
	}
	if bio.Valid {
		profile.Bio = &bio.String
	}
	if country.Valid {
		profile.Location = &country.String
	}
	if availabilityRaw.Valid && availabilityRaw.String != "" {
		if err := json.Unmarshal([]byte(availabilityRaw.String), &profile.AvailabilityData); err != nil {
			return nil, fmt.Errorf("failed to unmarshal availability JSON: %w", err)
		}
	} else {
		profile.AvailabilityData = []domain.AvailabilityPerDay{}
	}
	if hourlyRate.Valid {
		profile.HourlyBaseRate = &hourlyRate.Float64
	}

	// Parse languages
	if languagesStr != "{}" && languagesStr != "" {
		profile.Languages = strings.Split(languagesStr, ",")
	}

	// Parse categories
	if categoriesStr != "{}" && categoriesStr != "" {
		profile.Categories = strings.Split(categoriesStr, ",")
	}

	// Parse certifications JSON
	if string(certificationsJSON) != "[]" && len(certificationsJSON) > 0 {
		err = json.Unmarshal(certificationsJSON, &profile.Certifications)
		if err != nil {
			return nil, fmt.Errorf("failed to parse certifications JSON: %w", err)
		}
	}

	// Parse education JSON
	if string(educationJSON) != "[]" && len(educationJSON) > 0 {
		err = json.Unmarshal(educationJSON, &profile.Education)
		if err != nil {
			return nil, fmt.Errorf("failed to parse education JSON: %w", err)
		}
	}

	return &profile, nil
}

func (r *SessionRepostory) CreateSessionBooking(ctx context.Context, booking *domain.Bookings) (*domain.Bookings, error) {
	query, args, err := sq.
		Insert("session_bookings").
		Columns(
			"tutor_id",
			"student_id",
			"session_type",
			"booked_date",
			"booked_times",
			"special_request",
			"phone_number",
			"created_at",
			"updated_at",
		).
		Values(
			booking.TutorID,
			booking.StudentID,
			booking.SessionType,
			booking.BookedDate,
			pq.Array(booking.BookedTimes),
			booking.SpecialRequest,
			booking.PhoneNumber,
			time.Now(),
			time.Now(),
		).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&booking.ID,
	)

	if err != nil {
		return nil, err
	}

	return booking, nil
}
