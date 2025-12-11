package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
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
func (r *SessionRepostory) GetInstructorsCursor(ctx context.Context, search string, limit uint64, cursorCreatedAt string, cursorID string) ([]domain.InstructorProfile, error) {

	queryBuilder := sq.
		Select(
			"IP.ID",
			"IP.PROFILE_ID",
			"IP.INSTRUCTOR_RATING",
			"IP.YEARS_OF_EXPERIENCE",
			"IP.INTRODUCTION_VIDEO_URL",
			"IP.CREATED_AT",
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
		InnerJoin("AVAILABILITY A ON A.INSTRUCTOR_PROFILE_ID = IP.ID").
		Where("P.deleted_at IS NULL")

	if search != "" {
		search = strings.TrimSpace(search)
		ilikePattern := "%" + search + "%"

		searchCondition := sq.Or{

			sq.ILike{"P.FIRSTNAME": search},
			sq.ILike{"P.LASTNAME": search},
			sq.ILike{"CAT.NAME": search},

			sq.ILike{"P.FIRSTNAME": ilikePattern},
			sq.ILike{"P.LASTNAME": ilikePattern},
			sq.ILike{"CAT.NAME": ilikePattern},

			sq.Expr("similarity(P.FIRSTNAME, ?) > 0.3", search),
			sq.Expr("similarity(P.LASTNAME, ?) > 0.3", search),
			sq.Expr("similarity(CAT.NAME, ?) > 0.3", search),

			sq.Expr("soundex(P.FIRSTNAME) = soundex(?)", search),
			sq.Expr("soundex(P.LASTNAME) = soundex(?)", search),
			sq.Expr("soundex(CAT.NAME) = soundex(?)", search),
		}
		queryBuilder = queryBuilder.Where(searchCondition)
	}

	if cursorCreatedAt != "" && cursorID != "" {
		queryBuilder = queryBuilder.Where(
			sq.Expr("(IP.CREATED_AT, IP.ID) < (?, ?)", cursorCreatedAt, cursorID),
		)
	}

	query, args, err := queryBuilder.
		GroupBy(
			"IP.ID",
			"IP.PROFILE_ID",
			"IP.INSTRUCTOR_RATING",
			"IP.YEARS_OF_EXPERIENCE",
			"IP.INTRODUCTION_VIDEO_URL",
			"IP.CREATED_AT",
			"P.PROFILE_PIC",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.BIO",
			"P.COUNTRY",
			"PR.HOURLY_BASE_RATE",
		).
		OrderBy("IP.CREATED_AT DESC", "IP.ID DESC").
		Limit(limit).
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
			&instructor.ID,
			&instructor.ProfileID,
			&rating,
			&instructor.YearsOfExperience,
			&videoURL,
			&instructor.CreatedAt,
			&instructor.ProfilePic,
			&instructor.FirstName,
			&instructor.LastName,
			&instructor.Bio,
			&instructor.Country,
			&languagesStr,
			&categoriesStr,
			&hourlyRate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		if videoURL.Valid {
			instructor.IntroductionVideo = videoURL.String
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

func (r *SessionRepostory) GetInstructors(ctx context.Context, search string) ([]domain.InstructorProfile, error) {
	queryBuilder := sq.
		Select(
			"IP.PROFILE_ID",
			"IP.INSTRUCTOR_RATING",
			"IP.YEARS_OF_EXPERIENCE",
			"IP.SESSION_RATING",
			"V.ID",
			"V.INTRODUCTION_VIDEO_URL",
			"V.UPLOAD_ID",
			"V.ASSET_ID",
			"V.PLAYBACK_ID",
			"V.DURATION",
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
		LeftJoin("INSTRUCTOR_INTRO_VIDEOS V ON V.INSTRUCTOR_PROFILE_ID = IP.ID").
		InnerJoin("AVAILABILITY A ON A.INSTRUCTOR_PROFILE_ID = IP.ID").
		Where("P.deleted_at IS NULL")

	if search != "" {
		searchCondition := sq.Or{

			sq.ILike{"P.FIRSTNAME": search},
			sq.ILike{"P.LASTNAME": search},
			sq.ILike{"CAT.NAME": search},

			sq.ILike{"P.FIRSTNAME": "%" + search + "%"},
			sq.ILike{"P.LASTNAME": "%" + search + "%"},
			sq.ILike{"CAT.NAME": "%" + search + "%"},

			sq.Expr("similarity(P.FIRSTNAME, ?) > 0.3", search),
			sq.Expr("similarity(P.LASTNAME, ?) > 0.3", search),
			sq.Expr("similarity(CAT.NAME, ?) > 0.3", search),

			sq.Expr("soundex(P.FIRSTNAME) = soundex(?)", search),
			sq.Expr("soundex(P.LASTNAME) = soundex(?)", search),
			sq.Expr("soundex(CAT.NAME) = soundex(?)", search),
		}
		queryBuilder = queryBuilder.Where(searchCondition)
	}

	query, args, err := queryBuilder.
		GroupBy(
			"IP.PROFILE_ID",
			"IP.INSTRUCTOR_RATING",
			"IP.YEARS_OF_EXPERIENCE",
			"IP.SESSION_RATING",
			"P.PROFILE_PIC",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.BIO",
			"P.COUNTRY",
			"PR.HOURLY_BASE_RATE",
			"V.ID",
			"V.INTRODUCTION_VIDEO_URL",
			"V.UPLOAD_ID",
			"V.ASSET_ID",
			"V.PLAYBACK_ID",
			"V.DURATION",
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
		var videoID, introVideoURL, uploadID, assetID, playbackID sql.NullString
		var duration, sessionRating sql.NullFloat64

		err = rows.Scan(
			&instructor.ProfileID,
			&rating,
			&instructor.YearsOfExperience,
			&sessionRating,
			&videoID,
			&introVideoURL,
			&uploadID,
			&assetID,
			&playbackID,
			&duration,
			&instructor.ProfilePic,
			&instructor.FirstName,
			&instructor.LastName,
			&instructor.Bio,
			&instructor.Country,
			&languagesStr,
			&categoriesStr,
			&hourlyRate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		if introVideoURL.Valid {
			instructor.IntroductionVideo = introVideoURL.String
		}

		if videoID.Valid {
			instructor.Video = domain.IntroVideo{
				ID:                   videoID.String,
				IntroductionVideoURL: introVideoURL.String,
				UploadID:             uploadID.String,
				AssetID:              assetID.String,
				PlaybackID:           playbackID.String,
				Duration:             duration.Float64,
			}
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
		if sessionRating.Valid {
			instructor.SessionRating = sessionRating.Float64
		}

		instructors = append(instructors, instructor)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return instructors, nil
}

// func (r *SessionRepostory) GetInstructorProfileFromProfileID(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfile, error) {
// 	query := `
// 		SELECT
// 	IP.PROFILE_ID,
// 	IP.INSTRUCTOR_RATING,
// 	IP.YEARS_OF_EXPERIENCE,
// 	V.ID AS VIDEO_ID,
// 	V.INTRODUCTION_VIDEO_URL,
// 	V.UPLOAD_ID,
// 	V.ASSET_ID,
// 	V.PLAYBACK_ID,
// 	V.DURATION,
// 	P.PROFILE_PIC,
// 	P.FIRSTNAME,
// 	P.LASTNAME,
// 	P.BIO,
// 	P.COUNTRY,
// 	PR.HOURLY_BASE_RATE,
// 	ARRAY_AGG(DISTINCT L.NAME),
// 	ARRAY_AGG(DISTINCT CAT.NAME),
// 	CASE
// 		WHEN COUNT(A.DAY) = 0 THEN '[]'
// 		ELSE JSON_AGG(
// 			DISTINCT JSONB_BUILD_OBJECT(
// 				'available_data',
// 				A.AVAILABILITY_DATA,
// 				'day',
// 				A.DAY
// 			)
// 		)
// 	END AS Availability,
// 	CASE
// 		WHEN COUNT(C.CERTIFICATE_NAME) = 0 THEN '[]'
// 		ELSE JSON_AGG(
// 			DISTINCT JSONB_BUILD_OBJECT(
// 				'certificate_name',
// 				C.CERTIFICATE_NAME,
// 				'from_year',
// 				C.FROM_YEAR,
// 				'to_year',
// 				C.TO_YEAR
// 			)
// 		)
// 	END AS CERTIFICATIONS,
// 	CASE
// 		WHEN COUNT(EDU.DEGREE) = 0 THEN '[]'
// 		ELSE JSON_AGG(
// 			DISTINCT JSONB_BUILD_OBJECT(
// 				'degree',
// 				EDU.DEGREE,
// 				'university',
// 				EDU.UNIVERSITY,
// 				'from_year',
// 				EDU.FROM_YEAR,
// 				'to_year',
// 				EDU.TO_YEAR
// 			)
// 		)
// 	END AS EDUCATION
// FROM
// 	INSTRUCTOR_PROFILE IP
// 	LEFT JOIN PROFILE P ON IP.PROFILE_ID = P.ID
// 	LEFT JOIN INSTRUCTOR_LANGUAGES IL ON IL.INSTRUCTOR_PROFILE_ID = IP.ID
// 	LEFT JOIN CERTIFICATION C ON C.INSTRUCTOR_PROFILE_ID = IP.ID
// 	LEFT JOIN EDUCATION EDU ON EDU.INSTRUCTOR_PROFILE_ID = IP.ID
// 	LEFT JOIN AVAILABILITY A ON A.INSTRUCTOR_PROFILE_ID = IP.ID
// 	LEFT JOIN INSTRUCTOR_COURSE_CATEGORIES ICC ON ICC.INSTRUCTOR_PROFILE_ID = IP.ID
// 	LEFT JOIN PRICING PR ON PR.INSTRUCTOR_PROFILE_ID = IP.ID
// 	LEFT JOIN LANGUAGE L ON L.ID = IL.LANGUAGE_ID
// 	LEFT JOIN COURSE_CATEGORY CAT ON CAT.ID = ICC.COURSE_CATEGORY_ID
// 	LEFT JOIN INSTRUCTOR_INTRO_VIDEOS V ON V.INSTRUCTOR_PROFILE_ID = IP.ID
// WHERE
// 	IP.PROFILE_ID = $1 AND
// 	P.deleted_at IS NULL
// GROUP BY
// 	IP.PROFILE_ID,
// 	IP.INSTRUCTOR_RATING,
// 	IP.YEARS_OF_EXPERIENCE,
// 	P.PROFILE_PIC,
// 	P.FIRSTNAME,
// 	P.LASTNAME,
// 	P.BIO,
// 	P.COUNTRY,
// 	PR.HOURLY_BASE_RATE,
// 	V.ID,
//     V.INTRODUCTION_VIDEO_URL,
//     V.UPLOAD_ID,
//     V.ASSET_ID,
//     V.PLAYBACK_ID,
//     V.DURATION
// `

// 	var resp domain.InstructorProfile
// 	var langs, cats []string
// 	var availabilityRaw, certsRaw, eduRaw []byte
// 	var instructorRating sql.NullString
// 	var videoID, introVideoURL, uploadID, assetID, playbackID sql.NullString
// 	var duration sql.NullFloat64

// 	err := r.DB.QueryRow(ctx, query, profileID).Scan(
// 		&resp.ProfileID,
// 		&instructorRating,
// 		&resp.YearsOfExperience,
// 		&videoID,
// 		&introVideoURL,
// 		&uploadID,
// 		&assetID,
// 		&playbackID,
// 		&duration,
// 		&resp.ProfilePic,
// 		&resp.FirstName,
// 		&resp.LastName,
// 		&resp.Bio,
// 		&resp.Country,
// 		&resp.HourlyBaseRate,
// 		&langs,
// 		&cats,
// 		&availabilityRaw,
// 		&certsRaw,
// 		&eduRaw,
// 	)
// 	if err != nil {
// 		return nil, err
// 	}
// 	if introVideoURL.Valid {
// 		resp.IntroductionVideo = introVideoURL.String
// 	}

// 	if videoID.Valid {
// 		resp.Video = domain.IntroVideo{
// 			ID:                   videoID.String,
// 			IntroductionVideoURL: introVideoURL.String,
// 			UploadID:             uploadID.String,
// 			AssetID:              assetID.String,
// 			PlaybackID:           playbackID.String,
// 			Duration:             duration.Float64,
// 		}
// 	}

// 	if err := json.Unmarshal(availabilityRaw, &resp.Availability); err != nil {
// 		return nil, err
// 	}
// 	if err := json.Unmarshal(certsRaw, &resp.Certifications); err != nil {
// 		return nil, err
// 	}
// 	if err := json.Unmarshal(eduRaw, &resp.Education); err != nil {
// 		return nil, err
// 	}

// 	resp.Languages = langs
// 	resp.Categories = cats

// 	return &resp, nil
// }

func (r *SessionRepostory) GetInstructorProfileFromProfileID(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfile, error) {
	query := `
WITH instructor_base AS (
    SELECT
        IP.PROFILE_ID,
        IP.INSTRUCTOR_RATING,
        IP.YEARS_OF_EXPERIENCE,
        V.ID AS VIDEO_ID,
        V.INTRODUCTION_VIDEO_URL,
        V.UPLOAD_ID,
        V.ASSET_ID,
        V.PLAYBACK_ID,
        V.DURATION,
        P.ID AS PROFILE_ID_INT,
        P.USER_ID,
        P.PROFILE_PIC,
        P.FIRSTNAME,
        P.LASTNAME,
        P.BIO,
        P.COUNTRY,
        PR.HOURLY_BASE_RATE,
        ARRAY_AGG(DISTINCT L.NAME) AS LANGUAGES,
        ARRAY_AGG(DISTINCT CAT.NAME) AS CATEGORIES,

        CASE
            WHEN COUNT(A.DAY) = 0 THEN '[]'
            ELSE JSON_AGG(
                DISTINCT JSONB_BUILD_OBJECT(
                    'available_data', A.AVAILABILITY_DATA,
                    'day', A.DAY
                )
            )
        END AS availability,

        CASE
            WHEN COUNT(C.CERTIFICATE_NAME) = 0 THEN '[]'
            ELSE JSON_AGG(
                DISTINCT JSONB_BUILD_OBJECT(
                    'certificate_name', C.CERTIFICATE_NAME,
                    'from_year', C.FROM_YEAR,
                    'to_year', C.TO_YEAR
                )
            )
        END AS certifications,

        CASE
            WHEN COUNT(EDU.DEGREE) = 0 THEN '[]'
            ELSE JSON_AGG(
                DISTINCT JSONB_BUILD_OBJECT(
                    'degree', EDU.DEGREE,
                    'university', EDU.UNIVERSITY,
                    'from_year', EDU.FROM_YEAR,
                    'to_year', EDU.TO_YEAR
                )
            )
        END AS education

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
        LEFT JOIN INSTRUCTOR_INTRO_VIDEOS V ON V.INSTRUCTOR_PROFILE_ID = IP.ID

    WHERE
        IP.PROFILE_ID = $1
        AND P.deleted_at IS NULL

    GROUP BY
        IP.PROFILE_ID,
        IP.INSTRUCTOR_RATING,
        IP.YEARS_OF_EXPERIENCE,
        P.PROFILE_PIC,
        P.FIRSTNAME,
        P.LASTNAME,
        P.BIO,
        P.COUNTRY,
        PR.HOURLY_BASE_RATE,
        V.ID,
        V.INTRODUCTION_VIDEO_URL,
        V.UPLOAD_ID,
        V.ASSET_ID,
        V.PLAYBACK_ID,
        V.DURATION,
        P.ID,
        P.USER_ID
)

SELECT
    ib.PROFILE_ID,
    ib.INSTRUCTOR_RATING,
    ib.YEARS_OF_EXPERIENCE,
    ib.VIDEO_ID,
    ib.INTRODUCTION_VIDEO_URL,
    ib.UPLOAD_ID,
    ib.ASSET_ID,
    ib.PLAYBACK_ID,
    ib.DURATION,
    ib.PROFILE_PIC,
    ib.FIRSTNAME,
    ib.LASTNAME,
    ib.BIO,
    ib.COUNTRY,
    ib.HOURLY_BASE_RATE,
    ib.LANGUAGES,
    ib.CATEGORIES,
    ib.availability,
    ib.certifications,
    ib.education,
    COALESCE(bd.booked_dates, '[]') AS booked_dates

FROM instructor_base ib

LEFT JOIN LATERAL (
    SELECT JSON_AGG(
        JSON_BUILD_OBJECT(
            'date', t.booked_date,
            'slots', t.slots
        )
        ORDER BY t.booked_date
    ) AS booked_dates
    FROM (
        SELECT 
            sb_group.booked_date,
            ARRAY_AGG(DISTINCT sb_group.slot ORDER BY sb_group.slot) AS slots
        FROM (
            SELECT 
                SB.booked_date,
                slot
            FROM session_bookings SB
            CROSS JOIN LATERAL unnest(SB.booked_times) AS slot
            WHERE SB.tutor_id = ib.user_id
            AND SB.status IN ('pending', 'confirmed')
        ) AS sb_group
        GROUP BY sb_group.booked_date
    ) AS t
) bd ON TRUE
`

	var resp domain.InstructorProfile
	var langs, cats []string
	var availabilityRaw, certsRaw, eduRaw, bookedDatesRaw []byte
	var instructorRating sql.NullString
	var videoID, introVideoURL, uploadID, assetID, playbackID sql.NullString
	var duration sql.NullFloat64

	err := r.DB.QueryRow(ctx, query, profileID).Scan(
		&resp.ProfileID,
		&instructorRating,
		&resp.YearsOfExperience,
		&videoID,
		&introVideoURL,
		&uploadID,
		&assetID,
		&playbackID,
		&duration,
		&resp.ProfilePic,
		&resp.FirstName,
		&resp.LastName,
		&resp.Bio,
		&resp.Country,
		&resp.HourlyBaseRate,
		&langs,
		&cats,
		&availabilityRaw,
		&certsRaw,
		&eduRaw,
		&bookedDatesRaw,
	)
	if err != nil {
		return nil, err
	}

	// Handle nullable instructor rating
	if instructorRating.Valid {
		if rating, err := strconv.ParseFloat(instructorRating.String, 64); err == nil {
			resp.InstructorRating = rating
		}
	}

	// Handle introduction video URL
	if introVideoURL.Valid {
		resp.IntroductionVideo = introVideoURL.String
	}

	// Handle video details
	if videoID.Valid {
		resp.Video = domain.IntroVideo{
			ID:                   videoID.String,
			IntroductionVideoURL: introVideoURL.String,
			UploadID:             uploadID.String,
			AssetID:              assetID.String,
			PlaybackID:           playbackID.String,
			Duration:             duration.Float64,
		}
	}

	// Unmarshal JSON fields
	if err := json.Unmarshal(availabilityRaw, &resp.Availability); err != nil {
		return nil, fmt.Errorf("failed to unmarshal availability: %w", err)
	}
	if err := json.Unmarshal(certsRaw, &resp.Certifications); err != nil {
		return nil, fmt.Errorf("failed to unmarshal certifications: %w", err)
	}
	if err := json.Unmarshal(eduRaw, &resp.Education); err != nil {
		return nil, fmt.Errorf("failed to unmarshal education: %w", err)
	}
	if err := json.Unmarshal(bookedDatesRaw, &resp.BookedDates); err != nil {
		return nil, fmt.Errorf("failed to unmarshal booked dates: %w", err)
	}

	resp.Languages = langs
	resp.Categories = cats

	return &resp, nil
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
			"session_price",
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
			booking.SessionPrice,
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
func (r *SessionRepostory) GetInstructorPriceFromProfileID(ctx context.Context, profileID uuid.UUID) (float64, error) {
	query, args, err := sq.
		Select("HOURLY_BASE_RATE").
		From("PRICING PR").
		LeftJoin("INSTRUCTOR_PROFILE IP ON IP.ID = PR.INSTRUCTOR_PROFILE_ID").
		LeftJoin("PROFILE P ON P.ID =IP.PROFILE_ID ").
		Where(sq.Eq{"p.id": profileID}).
		Where("P.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return 0, err
	}
	var profile float64
	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&profile,
	)
	if err != nil {
		return 0, err
	}
	return profile, nil
}
func (r *SessionRepostory) GetAllSessionBookingList(ctx context.Context) ([]domain.SessionList, error) {
	query := `WITH
	INSTRUCTOR AS (
		SELECT
			S.ID AS BOOKING_ID,
			P.FIRSTNAME AS INSTRUCTOR_FIRST_NAME,
			P.LASTNAME AS INSTRUCTOR_LAST_NAME,
			S.SESSION_PRICE,
			S.BOOKED_DATE,
			ARRAY_AGG(DISTINCT CC.NAME) AS CATEGORIES,
			S.BOOKED_TIMES,
			S.STATUS,
			S.CREATED_AT
		FROM
			SESSION_BOOKINGS S
			LEFT JOIN USERS U ON U.ID = S.TUTOR_ID
			LEFT JOIN PROFILE P ON P.USER_ID = U.ID
			LEFT JOIN INSTRUCTOR_PROFILE IP ON IP.PROFILE_ID = P.ID
			LEFT JOIN INSTRUCTOR_COURSE_CATEGORIES ICC ON ICC.INSTRUCTOR_PROFILE_ID = IP.ID
			LEFT JOIN COURSE_CATEGORY CC ON CC.ID = ICC.COURSE_CATEGORY_ID
		WHERE
			P.DELETED_AT IS NULL
		GROUP BY
			P.FIRSTNAME,
			P.LASTNAME,
			S.SESSION_PRICE,
			S.BOOKED_DATE,
			S.BOOKED_TIMES,
			S.STATUS,
			S.ID,
			S.CREATED_AT
	),
	STUDENT AS (
		SELECT
			S.ID AS BOOKING_ID,
			P.FIRSTNAME STUDENT_FIRST_NAME,
			P.LASTNAME STUDENT_LAST_NAME,
			S.SPECIAL_REQUEST
		FROM
			SESSION_BOOKINGS S
			LEFT JOIN USERS U ON U.ID = S.STUDENT_ID
			LEFT JOIN PROFILE P ON P.USER_ID = U.ID
		WHERE
			P.DELETED_AT IS NULL
	)
SELECT
	S.ID,
	ST.SPECIAL_REQUEST,
	I.INSTRUCTOR_FIRST_NAME,
	I.INSTRUCTOR_LAST_NAME,
	I.SESSION_PRICE,
	I.BOOKED_DATE,
	I.CATEGORIES,
	ST.STUDENT_FIRST_NAME,
	ST.STUDENT_LAST_NAME,
	I.BOOKED_TIMES,
	I.STATUS,
	I.CREATED_AT
FROM
	SESSION_BOOKINGS S
	LEFT JOIN INSTRUCTOR I ON I.BOOKING_ID = S.ID
	LEFT JOIN STUDENT ST ON ST.BOOKING_ID = S.ID;`
	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []domain.SessionList

	for rows.Next() {
		var session domain.SessionList
		err := rows.Scan(
			&session.BookingID,
			&session.SpecialRequest,
			&session.InstructorFirstName,
			&session.InstructorLastName,
			&session.SessionPrice,
			&session.BookedDate,
			&session.Categories,
			&session.StudentFirstName,
			&session.StudentLastName,
			&session.BookedTimes,
			&session.Status,
			&session.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return sessions, nil
}
func (r *SessionRepostory) GetSessionBookingbyID(ctx context.Context, bookingID uuid.UUID) (*domain.SessionList, error) {

	args := []interface{}{
		bookingID,
	}
	query := `WITH
	INSTRUCTOR AS (
		SELECT
			S.ID AS BOOKING_ID,
			S.TUTOR_ID AS TUTOR_ID,
			P.FIRSTNAME AS INSTRUCTOR_FIRST_NAME,
			P.LASTNAME AS INSTRUCTOR_LAST_NAME,
			S.SESSION_PRICE,
			S.BOOKED_DATE,
			ARRAY_AGG(DISTINCT CC.NAME) AS CATEGORIES,
			S.BOOKED_TIMES,
			S.STATUS,
			S.CREATED_AT
		FROM
			SESSION_BOOKINGS S
			LEFT JOIN USERS U ON U.ID = S.TUTOR_ID
			LEFT JOIN PROFILE P ON P.USER_ID = U.ID
			LEFT JOIN INSTRUCTOR_PROFILE IP ON IP.PROFILE_ID = P.ID
			LEFT JOIN INSTRUCTOR_COURSE_CATEGORIES ICC ON ICC.INSTRUCTOR_PROFILE_ID = IP.ID
			LEFT JOIN COURSE_CATEGORY CC ON CC.ID = ICC.COURSE_CATEGORY_ID
		WHERE
			P.DELETED_AT IS NULL
		GROUP BY
			P.FIRSTNAME,
			P.LASTNAME,
			S.SESSION_PRICE,
			S.BOOKED_DATE,
			S.BOOKED_TIMES,
			S.STATUS,
			S.ID,
			S.CREATED_AT
	),
	STUDENT AS (
		SELECT
			S.ID AS BOOKING_ID,
			S.STUDENT_ID AS STUDENT_ID,
			P.FIRSTNAME STUDENT_FIRST_NAME,
			P.LASTNAME STUDENT_LAST_NAME,
			S.SPECIAL_REQUEST
		FROM
			SESSION_BOOKINGS S
			LEFT JOIN USERS U ON U.ID = S.STUDENT_ID
			LEFT JOIN PROFILE P ON P.USER_ID = U.ID
		WHERE
			P.DELETED_AT IS NULL
	)
SELECT
	S.ID,
	ST.SPECIAL_REQUEST,
	I.TUTOR_ID,
	ST.STUDENT_ID,
	I.INSTRUCTOR_FIRST_NAME,
	I.INSTRUCTOR_LAST_NAME,
	I.SESSION_PRICE,
	I.BOOKED_DATE,
	I.CATEGORIES,
	ST.STUDENT_FIRST_NAME,
	ST.STUDENT_LAST_NAME,
	I.BOOKED_TIMES,
	I.STATUS,
	I.CREATED_AT
FROM
	SESSION_BOOKINGS S
	LEFT JOIN INSTRUCTOR I ON I.BOOKING_ID = S.ID
	LEFT JOIN STUDENT ST ON ST.BOOKING_ID = S.ID
WHERE
	S.ID = $1`

	var session domain.SessionList
	err := r.DB.QueryRow(ctx, query, args...).Scan(
		&session.BookingID,
		&session.SpecialRequest,
		&session.TutorID,
		&session.StudentID,
		&session.InstructorFirstName,
		&session.InstructorLastName,
		&session.SessionPrice,
		&session.BookedDate,
		&session.Categories,
		&session.StudentFirstName,
		&session.StudentLastName,
		&session.BookedTimes,
		&session.Status,
		&session.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &session, nil
}

func (r *SessionRepostory) UpdateSessionBookings(ctx context.Context, booking *domain.Bookings) (*domain.Bookings, error) {

	ub := r.DB.QueryBuilder.Update("session_bookings").
		Set("status", sq.Expr("COALESCE(?, status)", booking.BookingStatus)).
		Set("admin_remarks", sq.Expr("COALESCE(?, admin_remarks)", booking.AdminRemarks)).
		Set("upload_file", sq.Expr("COALESCE(?, upload_file)", booking.UploadFile)).
		Set("updated_by", sq.Expr("COALESCE(?, updated_by)", booking.UpdatedBy)).
		Set("updated_at", sq.Expr("NOW()")).
		Suffix("RETURNING id, tutor_id,student_id, admin_remarks,status,booked_times").
		Where(sq.Eq{"id": booking.ID})

	if booking.ApprovedBy != uuid.Nil {
		ub = ub.Set("approved_by", booking.ApprovedBy)
	}

	query, args, err := ub.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err

	}
	var booked domain.Bookings
	err = r.DB.QueryRow(ctx, query, args...).Scan(&booked.ID,
		&booked.TutorID,
		&booked.StudentID,
		&booked.AdminRemarks,
		&booked.BookingStatus,
		&booked.BookedTimes,
	)
	if err != nil {
		return nil, err

	}

	return &booked, err
}
func (r *SessionRepostory) AddMeetLink(ctx context.Context, booking *domain.Bookings) error {

	query, args, err := sq.
		Update("session_bookings").
		Set("meet_link", sq.Expr("COALESCE(?, meet_link)", booking.MeetLink)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": booking.ID}).PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return err

	}
	_, err = r.DB.Exec(ctx, query, args...)
	if err != nil {
		return err

	}

	return nil
}

func (r *SessionRepostory) GetTutorBookings(ctx context.Context, tutorID uuid.UUID) ([]*domain.TutorSessionBooking, error) {
	var meetLink sql.NullString
	queryBuilder := sq.
		Select(
			"S.ID AS booking_id",
			"S.SESSION_PRICE",
			"S.MEET_LINK",
			"S.BOOKED_DATE",
			"P.FIRSTNAME AS student_first_name",
			"P.LASTNAME AS student_last_name",
			"P.EMAIL",
			"S.BOOKED_TIMES",
			"S.STATUS",
			"S.SPECIAL_REQUEST",
		).
		From("SESSION_BOOKINGS S").
		LeftJoin("USERS U ON U.ID = S.STUDENT_ID").
		LeftJoin("PROFILE P ON P.USER_ID = U.ID").
		Where(sq.Eq{"S.TUTOR_ID": tutorID}).
		Where(sq.Or{
			sq.Eq{"S.STATUS": "confirmed"},
			sq.Eq{"S.STATUS": "completed"},
		})

	sql, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.DB.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []*domain.TutorSessionBooking

	for rows.Next() {
		var booking domain.TutorSessionBooking
		err := rows.Scan(
			&booking.BookingID,
			&booking.SessionPrice,
			&meetLink,
			&booking.BookedDate,
			&booking.StudentFirst,
			&booking.StudentLast,
			&booking.Email,
			&booking.BookedTimes,
			&booking.Status,
			&booking.SpecialRequest,
		)
		if err != nil {
			return nil, err
		}
		if meetLink.Valid {
			booking.MeetLink = meetLink.String
		}
		bookings = append(bookings, &booking)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return bookings, nil
}
func (r *SessionRepostory) GetNumberOfBookingsfromTutorID(ctx context.Context, tutorID uuid.UUID) (int, error) {
	sql, arg, err := sq.
		Select("count(*)").
		From("SESSION_BOOKINGS ").
		Where(sq.Eq{"TUTOR_ID": tutorID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return 0, err
	}
	var count int

	err = r.DB.QueryRow(ctx, sql, arg...).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
func (r *SessionRepostory) GetRevenueFromTutorID(ctx context.Context, tutorID uuid.UUID) (float64, error) {
	sql, arg, err := sq.
		Select(" COALESCE(SUM(session_price), 0) AS revenue").
		From("SESSION_BOOKINGS").
		Where(sq.Eq{
			"tutor_id": tutorID,
			"status":   []string{"confirmed", "completed"},
		}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return 0, err
	}
	var revenue float64

	err = r.DB.QueryRow(ctx, sql, arg...).Scan(&revenue)
	if err != nil {
		return 0, err
	}
	return revenue, nil
}
func (r *SessionRepostory) UpcomingBookingsfromTutorID(ctx context.Context, tutorID uuid.UUID) (int, error) {
	sql, arg, err := sq.
		Select("COUNT(*)").
		From("SESSION_BOOKINGS").
		Where(sq.Eq{"TUTOR_ID": tutorID}).
		Where(sq.Eq{"status": "confirmed"}).
		Where("booked_date > NOW()").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return 0, err
	}
	var count int

	err = r.DB.QueryRow(ctx, sql, arg...).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
func (r *SessionRepostory) GetSessionSummary(ctx context.Context) (*domain.BookingStats, error) {
	query, args, err := sq.Select(
		"COUNT(*) AS total_sessions",
		"COUNT(*) FILTER (WHERE status = 'confirmed') AS confirmed_sessions",
		"COUNT(*) FILTER (WHERE status = 'pending') AS pending_sessions",
		"COUNT(*) FILTER (WHERE status = 'completed') AS completed_sessions",
		"COALESCE(SUM(session_price) FILTER (WHERE status IN ('confirmed','completed')), 0) AS total_revenue",
	).
		From("session_bookings").
		ToSql()
	if err != nil {
		return nil, err
	}

	var stats domain.BookingStats

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&stats.TotalSession,
		&stats.ConfirmedBookings,
		&stats.Pendingbookings,
		&stats.CompletedSessions,
		&stats.Revenue)
	if err != nil {
		return nil, err
	}
	return &stats, nil
}
func (r *SessionRepostory) GetStudentSessionBookings(ctx context.Context, studentID uuid.UUID) ([]*domain.StudentSessionBooking, error) {

	var meetLink sql.NullString
	query := `
	SELECT
		S.ID AS BOOKING_ID,
		S.SESSION_PRICE,
		S.MEET_LINK,
		S.BOOKED_DATE,
		P.PROFILE_PIC,
		P.FIRSTNAME AS Teacher_first_name,
		P.LASTNAME AS STUDENT_LAST_NAME,
		S.BOOKED_TIMES,
		S.STATUS,
		S.SPECIAL_REQUEST,
		ARRAY_AGG(DISTINCT CC.NAME) AS CATEGORIES
	FROM
		SESSION_BOOKINGS S
		LEFT JOIN USERS U ON U.ID = S.TUTOR_ID
		LEFT JOIN PROFILE P ON P.USER_ID = U.ID
		LEFT JOIN INSTRUCTOR_PROFILE IP ON IP.PROFILE_ID = P.ID
		LEFT JOIN INSTRUCTOR_COURSE_CATEGORIES ICC ON ICC.INSTRUCTOR_PROFILE_ID = IP.ID
		LEFT JOIN COURSE_CATEGORY CC ON CC.ID = ICC.COURSE_CATEGORY_ID
	WHERE
		S.STUDENT_ID = $1 AND
		P.DELETED_AT IS NULL
	GROUP BY
		S.ID,
		S.SESSION_PRICE,
		S.MEET_LINK,
		S.BOOKED_DATE,
		P.FIRSTNAME,
		P.LASTNAME,
		P.PROFILE_PIC,
		S.BOOKED_TIMES,
		S.STATUS,
		S.SPECIAL_REQUEST
	`

	rows, err := r.DB.Query(ctx, query, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []*domain.StudentSessionBooking

	for rows.Next() {
		var b domain.StudentSessionBooking

		err := rows.Scan(
			&b.BookingID,
			&b.SessionPrice,
			&meetLink,
			&b.BookedDate,
			&b.TeacherProfilePic,
			&b.TeacherFirst,
			&b.TeacherLast,
			&b.BookedTimes,
			&b.Status,
			&b.SpecialRequest,
			&b.Categories,
		)
		if err != nil {
			return nil, err
		}
		if meetLink.Valid {
			b.MeetLink = meetLink.String
		}

		bookings = append(bookings, &b)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}
func (r *SessionRepostory) GetTotalSessionsScheduled(ctx context.Context, tutorID uuid.UUID) (int, error) {

	query, args, err := sq.
		Select("COUNT(*)").
		From("SESSION_BOOKINGS S").
		Where(sq.Expr("S.STATUS IN ('confirmed', 'completed')")).
		Where(sq.Eq{"S.TUTOR_ID": tutorID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, err
	}

	var total int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&total)
	return total, err
}
func (r *SessionRepostory) GetSessionsCompleted(ctx context.Context, tutorID uuid.UUID) (int, error) {

	query, args, err := sq.
		Select("COUNT(*)").
		From("SESSION_BOOKINGS S").
		Where(sq.Eq{"S.TUTOR_ID": tutorID}).
		Where(sq.Eq{"S.STATUS": "completed"}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, err
	}

	var total int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&total)
	return total, err
}
func (r *SessionRepostory) GetUpcomingSessions(ctx context.Context, tutorID uuid.UUID) (int, error) {

	query, args, err := sq.
		Select("COUNT(*)").
		From("SESSION_BOOKINGS S").
		Where(sq.Eq{"S.TUTOR_ID": tutorID}).
		Where(sq.Eq{"S.STATUS": "confirmed"}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, err
	}

	var total int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&total)
	return total, err
}
func (r *SessionRepostory) GetStudentsAttended(ctx context.Context, tutorID uuid.UUID) (int, error) {

	query, args, err := sq.
		Select("COUNT(DISTINCT S.STUDENT_ID)").
		From("SESSION_BOOKINGS S").
		Where(sq.Eq{"S.TUTOR_ID": tutorID}).
		Where(sq.Eq{"S.STATUS": "completed"}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, err
	}

	var count int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}

func (r *SessionRepostory) GetSessionStatsForStudent(ctx context.Context, studentID uuid.UUID) (*domain.SessionStatsForStudent, error) {

	query := `
	SELECT
		COUNT(*) FILTER (
			WHERE s.student_id = $1
			AND s.status IN ('confirmed', 'completed')
		) AS sessions_booked,

		COUNT(*) FILTER (
			WHERE s.student_id = $1
			AND s.status = 'completed'
		) AS sessions_attended,

		COUNT(*) FILTER (
			WHERE s.student_id = $1
			AND s.status = 'confirmed'
		) AS upcoming_sessions
	FROM session_bookings s;
	`

	row := r.DB.QueryRow(ctx, query, studentID)

	var stats domain.SessionStatsForStudent
	err := row.Scan(
		&stats.SessionsBooked,
		&stats.SessionsAttended,
		&stats.UpcomingSessions,
	)

	if err != nil {
		return nil, err
	}

	return &stats, nil
}
