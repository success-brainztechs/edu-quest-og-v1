package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/lib/pq"

	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type CourseRepository struct {
	DB *postgres.DB
}

func NewCourseRepository(db *postgres.DB) *CourseRepository {
	return &CourseRepository{DB: db}
}

func (cr *CourseRepository) CreateCourse(ctx context.Context, course *domain.CourseAggegate) (*domain.CourseAggegate, error) {
	query, args, err := sq.
		Insert("courses").
		Columns("id", "title", "description", "level", "cover_image", "created_by", "category_id", "about_the_course", "prerequisites", "created_at", "updated_at").
		Values(course.Courses.ID, course.Courses.CourseTitle, course.Courses.CourseDescription, course.Courses.CourseLevel, course.Courses.CoverImage, course.Courses.CreatedBy, course.Courses.Category, pq.Array(course.Courses.AboutTheCourse),
			pq.Array(course.Courses.Prerequisites), course.Courses.CreatedAt, course.Courses.UpdatedAt).
		Suffix("RETURNING id, title, description,level, cover_image, created_by,category_id,about_the_course,prerequisites,created_at,updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&course.Courses.ID,
		&course.Courses.CourseTitle,
		&course.Courses.CourseDescription,
		&course.Courses.CourseLevel,
		&course.Courses.CoverImage,
		&course.Courses.CreatedBy,
		&course.CourseCategory.ID,
		&course.Courses.AboutTheCourse,
		&course.Courses.Prerequisites,
		&course.Courses.CreatedAt,
		&course.Courses.UpdatedAt,
	)

	if err != nil {
		if errCode := cr.DB.ErrorCode(err); errCode == "23505" {
			return nil, domain.ErrConflictingData
		}
		return nil, err
	}
	return course, nil

}

func (cr *CourseRepository) IsCourseTitleExists(ctx context.Context, title string, createdBy uuid.UUID) (bool, error) {
	query, args, err := sq.
		Select("1").
		From("courses").
		Where(sq.And{
			sq.Eq{"title": title},
			sq.Eq{"created_by": createdBy},
			sq.Expr("deleted_at IS NULL"),
		}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return false, err
	}

	var exists int
	err = cr.DB.QueryRow(ctx, query, args...).Scan(&exists)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (cr *CourseRepository) GetCategoryIdByCategoryName(ctx context.Context, coursecategory string) (uuid.UUID, error) {

	query, args, err := sq.
		Select("id").
		From("course_category").
		Where(sq.Eq{"name": coursecategory}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return uuid.Nil, err
	}
	var categoryId uuid.UUID

	err = cr.DB.QueryRow(ctx, query, args...).Scan(&categoryId)

	if err != nil {
		if err == pgx.ErrNoRows {
			return uuid.Nil, domain.ErrDataNotFound
		}
		return uuid.Nil, err
	}
	return categoryId, nil

}
func (cr *CourseRepository) GetCourseIDAndCreatedBy(ctx context.Context, courseId uuid.UUID) (*domain.CourseCreatedAndId, error) {
	query, args, err := sq.
		Select("id", "created_by").
		From("courses").
		Where(sq.Eq{"id": courseId}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	var course domain.CourseCreatedAndId
	err = cr.DB.QueryRow(ctx, query, args...).Scan(&course.CourseID, &course.CreatedBy)

	if err != nil {

		return nil, err
	}
	return &course, nil
}
func (cr *CourseRepository) GetCourseByID(ctx context.Context, courseID uuid.UUID) (*domain.Courses, error) {
	var course domain.Courses
	var duration, status, adminRemarks, pricingType sql.NullString

	var enrolledStudent sql.NullInt64
	var price sql.NullFloat64

	query, args, err := sq.
		Select("id",
			"title",
			"level",
			"description",
			"created_by",
			"category_id",
			"cover_image",
			"created_at",
			"updated_at",
			"price",
			"course_duration",
			"status",
			"admin_remarks",
			"about_the_course",
			"prerequisites",
			"pricing_type",
			"enrolled_student").
		From("courses").
		Where(sq.Eq{"id": courseID}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&course.ID,
		&course.CourseTitle,
		&course.CourseLevel,
		&course.CourseDescription,
		&course.CreatedBy,
		&course.Category,
		&course.CoverImage,
		&course.CreatedAt,
		&course.UpdatedAt,
		&price,
		&duration,
		&status,
		&adminRemarks,
		&course.AboutTheCourse,
		&course.Prerequisites,
		&pricingType,
		&enrolledStudent,
	)
	if adminRemarks.Valid {
		course.AdminRemarks = adminRemarks.String
	}
	if price.Valid {
		course.Price = price.Float64
	}
	if duration.Valid {
		course.Duration = duration.String
	}
	if status.Valid {
		course.Status = status.String
	}
	if pricingType.Valid {
		course.Pricing = pricingType.String
	}
	if enrolledStudent.Valid {
		course.EnrolledStudentCount = int(enrolledStudent.Int64)
	}

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrDataNotFound
		}
		return nil, err
	}

	return &course, nil
}
func (cr *CourseRepository) GetCourseListForAdmin(ctx context.Context) ([]*domain.CourseListForAdmin, error) {

	query, args, err := sq.
		Select("C.ID", "C.TITLE", "C.STATUS", "P.FIRSTNAME", "P.LASTNAME", "CC.NAME", "C.UPDATED_AT").
		From("courses c").
		LeftJoin("PROFILE P ON P.USER_ID = C.CREATED_BY").
		LeftJoin("COURSE_CATEGORY CC ON CC.ID = C.CATEGORY_ID").
		LeftJoin("INSTRUCTOR_PROFILE IP ON IP.PROFILE_ID = P.ID").
		Where("C.STATUS IN ('pending_review', 'rejected')").
		Where("IP.IS_VERIFIED = 'true'").
		Where("c.deleted_at IS NULL").
		OrderBy("C.CREATED_AT DESC").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := cr.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var courseList []*domain.CourseListForAdmin
	for rows.Next() {
		var course domain.CourseListForAdmin

		err := rows.Scan(
			&course.ID,
			&course.Title,
			&course.Status,
			&course.FirstName,
			&course.LastName,
			&course.Category,
			&course.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		courseList = append(courseList, &course)
	}

	return courseList, nil

}
func (cr *CourseRepository) GetCourseListForAdminPagination(ctx context.Context, searchTerm string, page, size uint64) ([]*domain.CourseListForAdmin, int, error) {
	offset := (page - 1) * size

	query := sq.
		Select(
			"C.ID",
			"C.TITLE",
			"C.STATUS",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"CC.NAME",
			"C.UPDATED_AT",
			"COUNT(*) OVER() AS TOTAL_COUNT",
		).
		From("COURSES C").
		LeftJoin("PROFILE P ON P.USER_ID = C.CREATED_BY").
		LeftJoin("COURSE_CATEGORY CC ON CC.ID = C.CATEGORY_ID").
		LeftJoin("INSTRUCTOR_PROFILE IP ON IP.PROFILE_ID = P.ID").
		Where(sq.Expr("C.STATUS IN ('pending_review', 'rejected','published')")).
		Where(sq.Expr("IP.IS_VERIFIED = TRUE")).
		Where(sq.Expr("C.DELETED_AT IS NULL")).
		OrderBy("C.CREATED_AT DESC").
		Limit(size).
		Offset(offset).
		PlaceholderFormat(sq.Dollar)

	if searchTerm != "" {
		ilikePattern := "%" + searchTerm + "%"
		safeTerm := strings.ReplaceAll(searchTerm, "'", "''")

		query = query.Where(
			sq.Or{
				sq.Expr("C.TITLE ILIKE ?", ilikePattern),
				sq.Expr("P.FIRSTNAME ILIKE ?", ilikePattern),
				sq.Expr("P.LASTNAME ILIKE ?", ilikePattern),
				sq.Expr("TRIM(COALESCE(P.FIRSTNAME, '') || ' ' || COALESCE(P.LASTNAME, '')) ILIKE ?", ilikePattern),
				sq.Expr(fmt.Sprintf("SOUNDEX(P.FIRSTNAME) = SOUNDEX('%s')", safeTerm)),
				sq.Expr(fmt.Sprintf("SOUNDEX(P.LASTNAME) = SOUNDEX('%s')", safeTerm)),
			},
		)
	}

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, 0, err
	}

	rows, err := cr.DB.Query(ctx, sqlStr, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var courseList []*domain.CourseListForAdmin
	var total int

	for rows.Next() {
		var c domain.CourseListForAdmin
		err := rows.Scan(
			&c.ID,
			&c.Title,
			&c.Status,
			&c.FirstName,
			&c.LastName,
			&c.Category,
			&c.UpdatedAt,
			&total,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan row: %w", err)
		}
		courseList = append(courseList, &c)
	}

	return courseList, total, nil
}

func (cr *CourseRepository) GetCourseWithInstructorByID(ctx context.Context, courseID uuid.UUID) (*domain.CourseWithInstructor, error) {
	query, args, err := sq.
		Select(
			"C.ID",
			"C.TITLE",
			"C.description",
			"C.LEVEL",
			"C.COVER_IMAGE",
			"C.CATEGORY_ID",
			"P.ID",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"P.EMAIL",
			"P.PHONENUMBER",
			"P.USER_ID",
			"IP.ID",
		).
		From("COURSES AS C").
		LeftJoin("PROFILE P ON P.USER_ID = C.CREATED_BY").
		LeftJoin("INSTRUCTOR_PROFILE IP ON IP.PROFILE_ID = P.ID").
		Where(sq.Eq{"C.ID": courseID}).
		Where("C.DELETED_AT IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build SQL: %w", err)
	}

	var course domain.CourseWithInstructor

	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&course.ID,
		&course.CourseTitle,
		&course.CourseDescription,
		&course.CourseLevel,
		&course.CoverImage,
		&course.Category,
		&course.Instructor.ID,
		&course.Instructor.FirstName,
		&course.Instructor.LastName,
		&course.Instructor.Email,
		&course.Instructor.PhoneNumber,
		&course.Instructor.UserID,
		&course.InstructorProfileID,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrDataNotFound
		}
		return nil, err
	}

	return &course, nil
}

func (cr *CourseRepository) UpdateCourse(ctx context.Context, course *domain.Courses) (*domain.Courses, error) {
	// Handle nullable values using helper functions
	title := nullString(course.CourseTitle)
	description := nullString(course.CourseDescription)
	categoryID := nullUUID(course.Category)
	level := nullString(course.CourseLevel)
	coverImage := nullString(course.CoverImage)
	price := nullFloat64(course.Price)

	query, args, err := sq.Update("courses").
		Set("title", sq.Expr("COALESCE(?, title)", title)).
		Set("description", sq.Expr("COALESCE(?, description)", description)).
		Set("category_id", sq.Expr("COALESCE(?, category_id)", categoryID)).
		Set("level", sq.Expr("COALESCE(?, level)", level)).
		Set("cover_image", sq.Expr("COALESCE(?, cover_image)", coverImage)).
		Set("price", sq.Expr("COALESCE(?, price)", price)).
		Set("updated_at", sq.Expr("NOW()")).
		Set("about_the_course", sq.Expr("COALESCE(?, about_the_course)", pq.Array(course.AboutTheCourse))).
		Set("prerequisites", sq.Expr("COALESCE(?, prerequisites)", pq.Array(course.Prerequisites))).
		Where(sq.Eq{"id": course.ID}).
		Suffix(`
			RETURNING 
				id, 
				title, 
				description, 
				category_id, 
				level, 
				cover_image,
				price,
				about_the_course,
				prerequisites,
				updated_at
		`).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	// Variables to hold nullable results
	var (
		descriptionResult sql.NullString
		priceResult       sql.NullFloat64
	)

	row := cr.DB.QueryRow(ctx, query, args...)
	if err := row.Scan(
		&course.ID,
		&course.CourseTitle,
		&descriptionResult,
		&course.Category,
		&course.CourseLevel,
		&course.CoverImage,
		&priceResult,
		&course.AboutTheCourse,
		&course.Prerequisites,
		&course.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("course not found; update failed")
		}
		return nil, fmt.Errorf("database execution error: %w", err)
	}

	// Set the nullable values back into the course struct
	course.CourseDescription = descriptionResult.String
	if priceResult.Valid {
		course.Price = priceResult.Float64
	} else {
		course.Price = 0
	}

	return course, nil
}

func (cr *CourseRepository) GetCourse(ctx context.Context, course *domain.Courses) ([]*domain.Courses, error) {
	query, args, err := sq.
		Select("id", "title", "status", "price").
		From("courses").
		Where(sq.Eq{"created_by": course.CreatedBy}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := cr.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var courses []*domain.Courses
	for rows.Next() {
		c := &domain.Courses{}
		if err := rows.Scan(&c.ID, &c.CourseTitle, &c.Status, &c.Price); err != nil {
			return nil, err
		}
		courses = append(courses, c)
	}

	return courses, nil
}
func (cr *CourseRepository) UpdateCoursePrice(ctx context.Context, pricing *domain.Price) (*domain.Price, error) {
	fmt.Println("I am at the correct function here.")
	query, args, err := sq.
		Update("courses").
		Set("price", pricing.Price).
		Set("pricing_type", pricing.PricingType).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": pricing.CourseID}).
		Suffix("RETURNING price, pricing_type").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	var result domain.Price
	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&result.Price,
		&result.PricingType,
	)

	if err != nil {
		return nil, err
	}
	return &result, nil

}
func (cr *CourseRepository) UpdateCourseUpdatedAt(ctx context.Context, courseID uuid.UUID) error {
	query, args, err := sq.
		Update("courses").
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": courseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = cr.DB.Exec(ctx, query, args...)

	if err != nil {
		return err
	}
	return nil

}
func (cr *CourseRepository) UpdateCourseRating(ctx context.Context, rating *domain.CourseRating) error {
	query, args, err := sq.
		Update("courses").
		Set("course_rating", rating.AvgCourseRating).
		Where(sq.Eq{"id": rating.CourseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return err
	}
	_, execErr := cr.DB.Exec(ctx, query, args...)

	if execErr != nil {

		return execErr
	}
	return nil

}

func (cr *CourseRepository) UpdateCourseStatus(ctx context.Context, status string, courseID uuid.UUID) (*domain.CourseStatus, error) {

	var cs domain.CourseStatus

	query, args, err := sq.
		Update("courses").
		Set("status", status).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": courseID}).
		Suffix("RETURNING status, id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&cs.Status,
		&cs.CourseID)
	if err != nil {
		return nil, err
	}

	return &cs, nil

}
func (cr *CourseRepository) GetCourseStatus(ctx context.Context, courseID uuid.UUID) (*domain.CourseStatus, error) {

	var cs domain.CourseStatus

	var adminRemarks sql.NullString
	query, args, err := sq.
		Select("id,status,admin_remarks").
		From("courses").
		Where(sq.Eq{"id": courseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&cs.CourseID,
		&cs.Status,
		&adminRemarks)
	if adminRemarks.Valid {
		cs.AdminRemarks = adminRemarks.String
	}
	if err != nil {
		return nil, err
	}

	return &cs, nil

}
func (cr *CourseRepository) UpdateCourseStatusByAdmin(ctx context.Context, c domain.CourseStatus) (*domain.CourseStatus, error) {
	var adminRemarks sql.NullString
	query, args, err := sq.
		Update("courses").
		Set("status", c.Status).
		Set("admin_remarks", c.AdminRemarks).
		Where(sq.Eq{"id": c.CourseID}).
		Suffix("RETURNING status, id,admin_remarks,title,created_by").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	var cs domain.CourseStatus
	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&cs.Status,
		&cs.CourseID,
		&adminRemarks,
		&cs.CourseTitle,
		&cs.CreatedBy)
	if err != nil {
		return nil, err
	}
	if adminRemarks.Valid {
		cs.AdminRemarks = adminRemarks.String
	}

	return &cs, nil

}
func (cr *CourseRepository) UpdateCourseDuration(ctx context.Context, duration string, courseID uuid.UUID) error {
	query, args, err := sq.
		Update("courses").
		Set("course_duration", duration).
		Where(sq.Eq{"id": courseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}
	_, execErr := cr.DB.Exec(ctx, query, args...)

	if execErr != nil {
		if errCode := cr.DB.ErrorCode(err); errCode == "23505" {
			return domain.ErrConflictingData
		}
		return execErr
	}
	return nil

}

func (cr *CourseRepository) GetDetailCourse(ctx context.Context, userID, courseID uuid.UUID) (*domain.CourseDetails, error) {
	query := `
WITH
    COURSE_DETAIL AS (
        SELECT
            C.ID AS COURSE_ID,
            C.TITLE,
			C.description,
            C.LEVEL,
            C.COVER_IMAGE,
            C.about_the_course,
			C.prerequisites,
            C.STATUS,
            C.PRICE,
			C.PRICING_TYPE,
			C.COURSE_DURATION,
			C.UPDATED_AT,
            CAT.NAME AS CATEGORY_NAME,
            CH.ID AS CHAPTER_ID,
            CH.TITLE AS CHAPTER_TITLE,
            CH.DESCRIPTION AS CHAPTER_DESCRIPTION,
            CH.CHAPTER_ORDER,
            CH.STATUS AS CHAPTER_STATUS,
            L.ID AS LESSON_ID,
            L.LESSON_TYPE,
            L.LESSON_ORDER,
			L.LESSON_DURATION,
            L.PREVIEW,
            V.ID AS VIDEO_ID,
            V.VIDEO_URL,
            V.TITLE AS VIDEO_TITLE,
			V.UPLOAD_ID,
            PDF.ID AS PDF_ID,
            PDF.PDF_URL,
            PDF.TITLE AS PDF_TITLE,
			(
				SELECT COUNT(*)
				FROM CHAPTERS CH2
				WHERE CH2.COURSE_ID = C.ID
				AND CH2.DELETED_AT IS NULL
				AND CH2.STATUS = 'published'
			) AS TOTAL_CHAPTER_COUNT,
			(
        	SELECT COUNT(*)
        	FROM LESSONS L2
        	WHERE L2.DELETED_AT IS NULL
          	AND L2.CHAPTER_ID IN (
				SELECT CH3.ID 
				FROM CHAPTERS CH3
				WHERE CH3.COURSE_ID = C.ID
				AND CH3.DELETED_AT IS NULL
				AND CH3.STATUS = 'published'
          )
    ) AS TOTAL_LESSON_COUNT
        FROM
            COURSES C
            JOIN USERS U ON U.ID = C.CREATED_BY AND U.DELETED_AT IS NULL
            JOIN COURSE_CATEGORY CAT ON CAT.ID = C.CATEGORY_ID AND CAT.DELETED_AT IS NULL
            LEFT JOIN CHAPTERS CH ON CH.COURSE_ID = C.ID AND CH.DELETED_AT IS NULL 
            LEFT JOIN LESSONS L ON L.CHAPTER_ID = CH.ID AND L.DELETED_AT IS NULL
            LEFT JOIN VIDEOS V ON V.LESSON_ID = L.ID AND V.DELETED_AT IS NULL
            LEFT JOIN PDF ON PDF.LESSON_ID = L.ID AND PDF.DELETED_AT IS NULL
        WHERE
            C.ID = $1 AND
            C.CREATED_BY = $2
        ORDER BY
            CH.CHAPTER_ORDER,
            L.LESSON_ORDER
    ),
    QUIZ_DETAIL AS (
        SELECT
            Q.LESSON_ID,
            Q.ID AS QUIZ_ID,
            Q.TITLE AS QUIZ_TITLE,
            Q.DESCRIPTION AS QUIZ_DESCRIPTION,
			Q.PASSING_SCORE,
			Q.TIME_LIMIT,
            JSON_AGG(
                JSON_BUILD_OBJECT(
                    'question_id', QUES.ID,
                    'title', QUES.TITLE,
                    'type', QUES.TYPE,
                    'explanation', QUES.EXPLANATION,
                    'answers', (
                        SELECT JSON_AGG(
                            JSON_BUILD_OBJECT(
                                'answer_id', A.ID,
                                'answer', A.ANSWER,
                                'is_correct', A.IS_CORRECT
                            )
                        )
                        FROM ANSWER A
                        WHERE A.QUESTION_ID = QUES.ID AND A.DELETED_AT IS NULL
                    )
                )
            ) FILTER (WHERE QUES.ID IS NOT NULL) AS QUESTIONS
        FROM
            QUIZ Q
            LEFT JOIN QUESTION QUES ON QUES.QUIZ_ID = Q.ID AND QUES.DELETED_AT IS NULL
        WHERE
            Q.DELETED_AT IS NULL
        GROUP BY
            Q.LESSON_ID, Q.ID, Q.TITLE, Q.DESCRIPTION
    )
SELECT
    C.*,
    Q.*
FROM
    COURSE_DETAIL C
    LEFT JOIN QUIZ_DETAIL Q ON Q.LESSON_ID = C.LESSON_ID
`

	rows, err := cr.DB.Query(ctx, query, courseID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	var courseDetail domain.CourseDetails
	chapterMap := make(map[uuid.UUID]*domain.ChapterAggregate)
	lessonMap := make(map[uuid.UUID]*domain.LessonAggregate)

	for rows.Next() {
		var (
			courseID            uuid.UUID
			courseTitle         string
			courseDescription   string
			courseLevel         string
			coverImage          string
			aboutTheCourse      []string
			coursePrerequisites []string
			courseStatus        string
			coursePrice         sql.NullFloat64
			coursePricing       sql.NullString
			courseDuration      sql.NullString
			updatedAt           sql.NullTime
			categoryName        sql.NullString
			chapterID           uuid.NullUUID
			chapterTitle        sql.NullString
			chapterDescription  sql.NullString
			chapterOrder        sql.NullInt16
			chapterStatus       sql.NullString
			lessonId            uuid.NullUUID
			lessonType          sql.NullString
			lessonOrder         sql.NullInt16
			lessonDuration      sql.NullString
			preview             sql.NullBool
			videoID             uuid.NullUUID
			videoUrl            sql.NullString
			videoTitle          sql.NullString
			videoUploadId       sql.NullString
			pdfID               uuid.NullUUID
			pdfUrl              sql.NullString
			pdfTitle            sql.NullString
			totalChapterCount   int
			totalLessonCount    int
			quizLessonID        uuid.NullUUID
			quizID              uuid.NullUUID
			quizTitle           sql.NullString
			quizDescription     sql.NullString
			quizPassingScore    sql.NullFloat64
			quizTimeLimit       sql.NullString
			questionsJson       []byte
		)

		if err := rows.Scan(
			&courseID,
			&courseTitle,
			&courseDescription,
			&courseLevel,
			&coverImage,
			&aboutTheCourse,
			&coursePrerequisites,
			&courseStatus,
			&coursePrice,
			&coursePricing,
			&courseDuration,
			&updatedAt,
			&categoryName,
			&chapterID,
			&chapterTitle,
			&chapterDescription,
			&chapterOrder,
			&chapterStatus,
			&lessonId,
			&lessonType,
			&lessonOrder,
			&lessonDuration,
			&preview,
			&videoID,
			&videoUrl,
			&videoTitle,
			&videoUploadId,
			&pdfID,
			&pdfUrl,
			&pdfTitle,
			&totalLessonCount,
			&totalChapterCount,
			&quizLessonID,
			&quizID,
			&quizTitle,
			&quizDescription,
			&quizPassingScore,
			&quizTimeLimit,
			&questionsJson,
		); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		if courseDetail.CourseAggegate.Courses.ID == uuid.Nil {
			courseDetail = domain.CourseDetails{
				CourseAggegate: domain.CourseAggegate{
					Courses: domain.Courses{
						ID:                courseID,
						CourseTitle:       courseTitle,
						CourseDescription: courseDescription,
						CourseLevel:       courseLevel,
						CoverImage:        coverImage,
						AboutTheCourse:    aboutTheCourse,
						Prerequisites:     coursePrerequisites,
						Status:            courseStatus,
						Price:             coursePrice.Float64,
						Pricing:           coursePricing.String,
						Duration:          courseDuration.String,
						LessonCount:       totalLessonCount,
						ChapterCount:      totalChapterCount,
						UpdatedAt:         updatedAt.Time,
					},
					CourseCategory: &domain.CourseCategory{
						Name: categoryName.String,
					},
				},
				Chapters: []domain.ChapterAggregate{},
			}
		}

		if chapterID.Valid {
			if _, exists := chapterMap[chapterID.UUID]; !exists {
				chapterMap[chapterID.UUID] = &domain.ChapterAggregate{
					Chapters: domain.Chapters{
						ID:          chapterID.UUID,
						CourseID:    courseID,
						Title:       chapterTitle.String,
						Description: chapterDescription.String,
						Status:      chapterStatus.String,
						Order:       int(chapterOrder.Int16),
					},
					Lessons: []domain.LessonAggregate{},
				}
			}
		}

		if lessonId.Valid {
			if _, exists := lessonMap[lessonId.UUID]; !exists {
				lessonAgg := domain.LessonAggregate{
					Lessons: domain.Lessons{
						ID:         lessonId.UUID,
						LessonType: lessonType.String,
						Order:      int(lessonOrder.Int16),
						Duration:   lessonDuration.String,
						Preview:    preview.Bool,
					},
				}

				if videoID.Valid {
					lessonAgg.Video = &domain.Video{
						Id:       videoID.UUID,
						Title:    videoTitle.String,
						VideoUrl: videoUrl.String,
						UploadID: videoUploadId.String,
					}
				}

				if pdfID.Valid {
					lessonAgg.Pdf = &domain.Pdf{
						Id:     pdfID.UUID,
						Title:  pdfTitle.String,
						PdfUrl: pdfUrl.String,
					}
				}

				if quizID.Valid && len(questionsJson) > 0 {
					var questions []struct {
						QuestionID  uuid.UUID `json:"question_id"`
						Title       string    `json:"title"`
						Type        string    `json:"type"`
						Explanation string    `json:"explanation"`
						Answers     []struct {
							AnswerID  uuid.UUID `json:"answer_id"`
							Answer    string    `json:"answer"`
							IsCorrect bool      `json:"is_correct"`
						} `json:"answers"`
					}

					if err := json.Unmarshal(questionsJson, &questions); err != nil {
						return nil, fmt.Errorf("failed to unmarshal questions: %w", err)
					}

					quizAgg := domain.QuizAggregate{
						Quiz: domain.Quiz{
							Id:           quizID.UUID,
							Title:        quizTitle.String,
							Description:  quizDescription.String,
							PassingScore: quizPassingScore.Float64,
							TimeLimit:    quizTimeLimit.String,
						},
						Questions: make([]domain.QuestionAggregate, 0, len(questions)),
					}

					for _, q := range questions {
						question := domain.QuestionAggregate{
							Question: domain.Question{
								Id:          q.QuestionID,
								Title:       q.Title,
								Type:        q.Type,
								Explanation: q.Explanation,
							},
							Answers: make([]domain.Answer, 0, len(q.Answers)),
						}

						for _, a := range q.Answers {
							question.Answers = append(question.Answers, domain.Answer{
								Id:        a.AnswerID,
								Answer:    a.Answer,
								IsCorrect: a.IsCorrect,
							})
						}

						quizAgg.Questions = append(quizAgg.Questions, question)
					}

					lessonAgg.Quiz = &quizAgg
				}

				lessonMap[lessonId.UUID] = &lessonAgg
				if chapterID.Valid {
					chapterMap[chapterID.UUID].Lessons = append(chapterMap[chapterID.UUID].Lessons, lessonAgg)
				}
			}
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error while iterating rows: %w", err)
	}

	for _, chapter := range chapterMap {
		courseDetail.Chapters = append(courseDetail.Chapters, *chapter)
	}

	return &courseDetail, nil
}

func (cr *CourseRepository) DeleteCourseByID(ctx context.Context, courseID uuid.UUID) error {

	tx, err := cr.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	query, args, err := sq.
		Update("courses").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": courseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return err
	}

	_, err = cr.DB.Exec(ctx, query, args...)
	if err != nil {

		return err
	}
	ch_query, args, err := sq.
		Update("chapters").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"course_id": courseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return err
	}

	_, err = cr.DB.Exec(ctx, ch_query, args...)
	if err != nil {

		return err
	}

	lquery, args, err := sq.
		Update("lessons").
		Set("deleted_at", time.Now()).
		Where("chapter_id IN (SELECT id FROM chapters WHERE course_id = ?)", courseID).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {

		return err
	}

	_, err = cr.DB.Exec(ctx, lquery, args...)

	if err != nil {

		return err
	}

	vquery, args, err := sq.
		Update("videos").
		Set("deleted_at", time.Now()).
		Where("id IN (SELECT video_id FROM lessons WHERE chapter_id IN (Select id FROM chapters Where course_id = ?))", courseID).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {

		return err
	}

	_, err = cr.DB.Exec(ctx, vquery, args...)

	if err != nil {

		return err
	}

	pquery, args, err := sq.
		Update("pdf").
		Set("deleted_at", time.Now()).
		Where("id IN (SELECT pdf_id FROM lessons WHERE chapter_id IN (Select id FROM chapters Where course_id = ?))", courseID).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {

		return err
	}

	_, err = cr.DB.Exec(ctx, pquery, args...)

	if err != nil {

		return err
	}

	qquery, args, err := sq.
		Update("quiz").
		Set("deleted_at", time.Now()).
		Where("id IN (SELECT quiz_id FROM lessons WHERE chapter_id IN (Select id FROM chapters Where course_id = ?))", courseID).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}
	_, err = cr.DB.Exec(ctx, qquery, args...)

	if err != nil {
		return err
	}

	rquery, args, err := sq.
		Update("question").
		Set("deleted_at", time.Now()).
		Where("quiz_id IN (SELECT quiz_id FROM lessons WHERE chapter_id IN (Select id FROM chapters Where course_id = ?))", courseID).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = cr.DB.Exec(ctx, rquery, args...)

	if err != nil {
		return err
	}

	squery, args, err := sq.
		Update("answer").
		Set("deleted_at", time.Now()).
		Where("question_id IN (SELECT id FROM question WHERE quiz_id IN (SELECT quiz_id FROM lessons WHERE chapter_id IN (Select id FROM chapters Where course_id = ?)))", courseID).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = cr.DB.Exec(ctx, squery, args...)

	if err != nil {
		return err
	}

	return nil

}

func (r *CourseRepository) GetAllCourseByInstructorID(ctx context.Context, instructorID uuid.UUID, size, page uint64) ([]*domain.CourseList, error) {

	var courseRate, price sql.NullFloat64
	var enrolledStudent, reviewCount sql.NullInt16
	var duration sql.NullString

	query := `
        SELECT
	C.ID,
	C.TITLE,
	C.DESCRIPTION,
	C.PRICE,
	C.LEVEL,
	C.COVER_IMAGE,
	C.COURSE_RATING,
	C.STATUS,
	C.CREATED_AT,
	C.UPDATED_AT,
	COUNT(DISTINCT L.ID) AS LESSON_COUNT,
	P.FIRSTNAME,
	P.LASTNAME,
	CC.NAME,
	C.COURSE_DURATION,
	C.ENROLLED_STUDENT AS ENROLLED_STUDENT,
	COUNT(CR.COURSE_ID) AS REVIEW_COUNT,
	COUNT(*) OVER () AS TOTAL_COUNT
FROM
	COURSES C
	LEFT JOIN CHAPTERS CH ON CH.COURSE_ID = C.ID
	AND CH.DELETED_AT IS NULL
	LEFT JOIN LESSONS L ON L.CHAPTER_ID = CH.ID
	AND L.DELETED_AT IS NULL
	LEFT JOIN COURSE_CATEGORY AS CC ON CC.ID = C.CATEGORY_ID
	LEFT JOIN USERS AS U ON U.ID = C.CREATED_BY
	LEFT JOIN ENROLLMENTS AS E ON E.COURSE_ID = C.ID
	LEFT JOIN PROFILE AS P ON P.USER_ID = U.ID
	LEFT JOIN RATINGS AS R ON R.COURSE_ID = C.ID
	LEFT JOIN COURSE_RATING AS CR ON CR.COURSE_ID = C.ID
	AND CR.RATING_TOKEN IS NULL
WHERE
	C.CREATED_BY = $1
	AND C.DELETED_AT IS NULL
GROUP BY
	C.ID,
	C.TITLE,
	C.PRICE,
	C.LEVEL,
	C.COVER_IMAGE,
	C.COURSE_RATING,
	P.FIRSTNAME,
	P.LASTNAME,
	CC.NAME,
	C.COURSE_DURATION,
	C.CREATED_AT
ORDER BY
	C.CREATED_AT DESC
    `

	rows, err := r.DB.Query(ctx, query, instructorID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var courses []*domain.CourseList
	for rows.Next() {
		var c domain.CourseList
		err := rows.Scan(
			&c.ID,
			&c.CourseTitle,
			&c.CourseDescription,
			&price,
			&c.CourseLevel,
			&c.CoverImage,
			&courseRate,
			&c.Status,
			&c.CreatedAt,
			&c.UpdatedAt,
			&c.LessonCount,
			&c.FirstName,
			&c.Lastname,
			&c.Category,
			&duration,
			&enrolledStudent,
			&reviewCount,
			&c.TotalCount,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		if reviewCount.Valid {
			c.ReviewCount = reviewCount.Int16
		}
		if courseRate.Valid {
			c.Rating = courseRate.Float64
		}
		if price.Valid {
			c.Price = price.Float64
		}
		if duration.Valid {
			c.Duration = duration.String
		}
		if enrolledStudent.Valid {
			c.EnrolledStudentCount = int(enrolledStudent.Int16)
		}
		courses = append(courses, &c)
	}

	return courses, nil
}
func (cr *CourseRepository) GetAllCourseCursor(ctx context.Context, categoryIDs []string, usersIDs []string, limit uint64, searchTerm, cursorCreatedAt string, cursorID string) ([]*domain.CourseList, error) {
	var rating sql.NullFloat64
	var price sql.NullFloat64
	var enrolleStudent sql.NullInt16

	query := sq.
		Select(
			"C.ID",
			"C.TITLE",
			"C.PRICE",
			"C.LEVEL",
			"C.COVER_IMAGE",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"CC.NAME",
			"C.COURSE_DURATION",
			"C.COURSE_RATING AS COURSE_RATING",
			"C.ENROLLED_STUDENT",
			"C.CREATED_AT",
		).
		From("COURSES C").
		LeftJoin("COURSE_CATEGORY AS CC ON CC.ID = C.CATEGORY_ID").
		LeftJoin("USERS AS U ON U.ID = C.CREATED_BY").
		LeftJoin("PROFILE AS P ON P.USER_ID = U.ID").
		Where(sq.Eq{"C.STATUS": "published"}).
		Where(sq.Expr("C.DELETED_AT IS NULL"))

	if len(categoryIDs) > 0 {
		query = query.Where(sq.Eq{"C.CATEGORY_ID": categoryIDs})
	}
	if len(usersIDs) > 0 {
		query = query.Where(sq.Eq{"C.CREATED_BY": usersIDs})
	}
	if searchTerm != "" {
		ilikePattern := "%" + searchTerm + "%"
		safeTerm := strings.ReplaceAll(searchTerm, "'", "''")

		query = query.Where(
			sq.Or{
				sq.Expr("C.TITLE ILIKE ?", ilikePattern),
				sq.Expr("P.FIRSTNAME ILIKE ?", ilikePattern),
				sq.Expr("P.LASTNAME ILIKE ?", ilikePattern),
				sq.Expr("TRIM(COALESCE(P.FIRSTNAME, '') || ' ' || COALESCE(P.LASTNAME, '')) ILIKE ?", ilikePattern),
				sq.Expr(fmt.Sprintf("SOUNDEX(P.FIRSTNAME) = SOUNDEX('%s')", safeTerm)),
				sq.Expr(fmt.Sprintf("SOUNDEX(P.LASTNAME) = SOUNDEX('%s')", safeTerm)),
			},
		)
	}

	if cursorCreatedAt != "" && cursorID != "" {
		query = query.Where(sq.Expr("(C.CREATED_AT, C.ID) < (?, ?)", cursorCreatedAt, cursorID))
	}

	query = query.
		GroupBy(
			"C.ID",
			"C.TITLE",
			"C.PRICE",
			"C.LEVEL",
			"C.COVER_IMAGE",
			"C.COURSE_RATING",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"CC.NAME",
			"C.COURSE_DURATION",
			"C.CREATED_AT",
		).
		OrderBy("C.CREATED_AT DESC", "C.ID DESC").
		Limit(limit)

	sqlQuery, args, err := query.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := cr.DB.Query(ctx, sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var courseList []*domain.CourseList
	for rows.Next() {
		var course domain.CourseList
		err := rows.Scan(
			&course.ID,
			&course.CourseTitle,
			&price,
			&course.CourseLevel,
			&course.CoverImage,
			&course.FirstName,
			&course.Lastname,
			&course.Category,
			&course.Duration,
			&rating,
			&enrolleStudent,
			&course.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		if enrolleStudent.Valid {
			course.EnrolledStudentCount = int(enrolleStudent.Int16)
		}
		if price.Valid {
			course.Price = price.Float64
		}
		if rating.Valid {
			course.Rating = rating.Float64
		}
		courseList = append(courseList, &course)
	}

	return courseList, nil
}

func (cr *CourseRepository) GetAllCourse(ctx context.Context, categoryIDs []string, usersIDs []string, page, size uint64, searchTerm string) ([]*domain.CourseList, int, error) {
	var rating sql.NullFloat64
	var price sql.NullFloat64
	var totalCount int
	var enrolleStudent sql.NullInt16

	query := sq.
		Select(
			"C.ID",
			"C.TITLE",
			"C.PRICE",
			"C.LEVEL",
			"C.COVER_IMAGE",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"CC.NAME",
			"C.COURSE_DURATION",
			"C.COURSE_RATING AS COURSE_RATING",
			"C.ENROLLED_STUDENT",
			"COUNT(*) OVER () AS TOTAL_COUNT",
		).
		From("COURSES C").
		LeftJoin("COURSE_CATEGORY AS CC ON CC.ID = C.CATEGORY_ID").
		LeftJoin("USERS AS U ON U.ID = C.CREATED_BY").
		LeftJoin("PROFILE AS P ON P.USER_ID = U.ID").
		LeftJoin("RATINGS AS R ON R.COURSE_ID = C.ID").
		Where(sq.Eq{"C.STATUS": "published"}).
		Where(sq.Expr("C.DELETED_AT IS NULL")).
		GroupBy(
			"C.ID",
			"C.TITLE",
			"C.PRICE",
			"C.LEVEL",
			"C.COVER_IMAGE",
			"C.COURSE_RATING",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"CC.NAME",
			"C.COURSE_DURATION",
			"C.CREATED_AT",
		).
		OrderBy("C.CREATED_AT DESC").
		Limit(size).Offset((page - 1) * size)

	if len(categoryIDs) > 0 {
		query = query.Where(sq.Eq{"c.category_id": categoryIDs})
	}
	if len(usersIDs) > 0 {
		query = query.Where(sq.Eq{"c.created_by": usersIDs})
	}
	if searchTerm != "" {
		ilikePattern := "%" + searchTerm + "%"
		safeTerm := strings.ReplaceAll(searchTerm, "'", "''")

		query = query.Where(
			sq.Or{
				sq.Expr("C.TITLE ILIKE ?", ilikePattern),
				sq.Expr("P.FIRSTNAME ILIKE ?", ilikePattern),
				sq.Expr("P.LASTNAME ILIKE ?", ilikePattern),
				sq.Expr("TRIM(COALESCE(P.FIRSTNAME, '') || ' ' || COALESCE(P.LASTNAME, '')) ILIKE ?", ilikePattern),
				sq.Expr(fmt.Sprintf("SOUNDEX(P.FIRSTNAME) = SOUNDEX('%s')", safeTerm)),
				sq.Expr(fmt.Sprintf("SOUNDEX(P.LASTNAME) = SOUNDEX('%s')", safeTerm)),
			},
		)
	}

	sqlQuery, args, err := query.PlaceholderFormat(sq.Dollar).ToSql()

	if err != nil {
		return nil, 0, err
	}

	rows, err := cr.DB.Query(ctx, sqlQuery, args...)

	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var courseList []*domain.CourseList

	for rows.Next() {
		var course domain.CourseList

		err := rows.Scan(
			&course.ID,
			&course.CourseTitle,
			&price,
			&course.CourseLevel,
			&course.CoverImage,
			&course.FirstName,
			&course.Lastname,
			&course.Category,
			&course.Duration,
			&rating,
			&enrolleStudent,
			&totalCount,
		)
		if err != nil {
			return nil, 0, err
		}
		if enrolleStudent.Valid {
			course.EnrolledStudentCount = int(enrolleStudent.Int16)
		}
		if price.Valid {
			course.Price = price.Float64
		} else {
			course.Price = 0
		}
		if rating.Valid {
			course.Rating = rating.Float64
		} else {
			course.Rating = 0
		}
		courseList = append(courseList, &course)

	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return courseList, totalCount, nil

}

// func (cr *CourseRepository) GetAllCourse1(ctx context.Context, categoryIDs []string, usersIDs []string, cursor *time.Time, size uint64, searchTerm string) ([]*domain.CourseList, *time.Time, error) {
// 	var rating sql.NullFloat64
// 	var price sql.NullFloat64
// 	var enrolleStudent sql.NullInt16

// 	query := sq.
// 		Select(
// 			"C.ID",
// 			"C.TITLE",
// 			"C.PRICE",
// 			"C.LEVEL",
// 			"C.COVER_IMAGE",
// 			"P.FIRSTNAME",
// 			"P.LASTNAME",
// 			"CC.NAME",
// 			"C.COURSE_DURATION",
// 			"C.COURSE_RATING AS COURSE_RATING",
// 			"C.ENROLLED_STUDENT",
// 			"C.CREATED_AT",
// 		).
// 		From("COURSES C").
// 		LeftJoin("COURSE_CATEGORY AS CC ON CC.ID = C.CATEGORY_ID").
// 		LeftJoin("USERS AS U ON U.ID = C.CREATED_BY").
// 		LeftJoin("PROFILE AS P ON P.USER_ID = U.ID").
// 		LeftJoin("RATINGS AS R ON R.COURSE_ID = C.ID").
// 		Where(sq.Eq{"C.STATUS": "published"}).
// 		Where(sq.Expr("C.DELETED_AT IS NULL")).
// 		GroupBy(
// 			"C.ID",
// 			"C.TITLE",
// 			"C.PRICE",
// 			"C.LEVEL",
// 			"C.COVER_IMAGE",
// 			"C.COURSE_RATING",
// 			"P.FIRSTNAME",
// 			"P.LASTNAME",
// 			"CC.NAME",
// 			"C.COURSE_DURATION",
// 			"C.CREATED_AT",
// 		).
// 		OrderBy("C.CREATED_AT DESC").
// 		Limit(size)

// 	if len(categoryIDs) > 0 {
// 		query = query.Where(sq.Eq{"C.CATEGORY_ID": categoryIDs})
// 	}
// 	if len(usersIDs) > 0 {
// 		query = query.Where(sq.Eq{"C.CREATED_BY": usersIDs})
// 	}

// 	if cursor != nil {
// 		query = query.Where(sq.Lt{"C.CREATED_AT": *cursor})
// 	}

// 	if searchTerm != "" {
// 		ilikePattern := "%" + searchTerm + "%"
// 		safeTerm := strings.ReplaceAll(searchTerm, "'", "''")
// 		query = query.Where(
// 			sq.Or{
// 				sq.Expr("C.TITLE ILIKE ?", ilikePattern),
// 				sq.Expr("P.FIRSTNAME ILIKE ?", ilikePattern),
// 				sq.Expr("P.LASTNAME ILIKE ?", ilikePattern),
// 				sq.Expr("TRIM(COALESCE(P.FIRSTNAME, '') || ' ' || COALESCE(P.LASTNAME, '')) ILIKE ?", ilikePattern),
// 				sq.Expr(fmt.Sprintf("SOUNDEX(P.FIRSTNAME) = SOUNDEX('%s')", safeTerm)),
// 				sq.Expr(fmt.Sprintf("SOUNDEX(P.LASTNAME) = SOUNDEX('%s')", safeTerm)),
// 			},
// 		)
// 	}

// 	sqlQuery, args, err := query.PlaceholderFormat(sq.Dollar).ToSql()
// 	if err != nil {
// 		return nil, nil, err
// 	}

// 	rows, err := cr.DB.Query(ctx, sqlQuery, args...)
// 	if err != nil {
// 		return nil, nil, err
// 	}
// 	defer rows.Close()

// 	var courseList []*domain.CourseList
// 	var lastCursor *time.Time

// 	for rows.Next() {
// 		var course domain.CourseList
// 		var createdAt time.Time

// 		err := rows.Scan(
// 			&course.ID,
// 			&course.CourseTitle,
// 			&price,
// 			&course.CourseLevel,
// 			&course.CoverImage,
// 			&course.FirstName,
// 			&course.Lastname,
// 			&course.Category,
// 			&course.Duration,
// 			&rating,
// 			&enrolleStudent,
// 			&createdAt,
// 		)
// 		if err != nil {
// 			return nil, nil, err
// 		}

// 		if enrolleStudent.Valid {
// 			course.EnrolledStudentCount = int(enrolleStudent.Int16)
// 		}
// 		if price.Valid {
// 			course.Price = price.Float64
// 		}
// 		if rating.Valid {
// 			course.Rating = rating.Float64
// 		}

// 		courseList = append(courseList, &course)
// 		lastCursor = &createdAt // 🔹 track last cursor
// 	}

// 	if err = rows.Err(); err != nil {
// 		return nil, nil, err
// 	}

// 	return courseList, lastCursor, nil
// }

func (cr *CourseRepository) GetInstructorDetailByCourseID(ctx context.Context, courseID uuid.UUID) (*domain.Profile, error) {
	query, args, err := sq.
		Select("P.ID", "P.FIRSTNAME", "P.LASTNAME", "P.EMAIL", "P.PHONENUMBER", "C.CREATED_BY").
		From("COURSES AS C").
		LeftJoin("PROFILE P ON P.USER_ID = C.CREATED_BY").
		Where(sq.Eq{"C.ID": courseID}).
		Where("c.deleted_at is NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return nil, err
	}
	var instructor domain.Profile
	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&instructor.ID,
		&instructor.FirstName,
		&instructor.LastName,
		&instructor.Email,
		&instructor.PhoneNumber,
		&instructor.UserID)
	if err != nil {

		return nil, err
	}

	return &instructor, nil
}

func (cr *CourseRepository) GetInstructorNameOfPublishedCourse(ctx context.Context) ([]*domain.InstructorList, error) {
	query, args, err := sq.
		Select("u.id,CONCAT(p.firstname, ' ', p.lastname) AS name, COUNT(*) as COUNT").
		From("COURSES AS C").
		Join("USERS AS U ON U.ID = C.CREATED_BY").
		Join("PROFILE AS P ON P.USER_ID = U.ID").
		Join("ROLE AS R ON R.ID = U.ROLE_ID	").
		Where(sq.Eq{"r.role_type": "ROLE_INSTRUCTOR"}).
		Where(sq.Eq{"c.status": "published"}).
		Where("c.deleted_at is NULL").
		GroupBy("name,u.id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	rows, err := cr.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var instructors []*domain.InstructorList

	for rows.Next() {
		var instructor domain.InstructorList
		err := rows.Scan(&instructor.UserID, &instructor.InstructorName, &instructor.Count)
		if err != nil {
			return nil, err
		}

		// Append the name to the list
		instructors = append(instructors, &instructor)
	}

	if len(instructors) == 0 {
		return nil, fmt.Errorf("no instructors found")
	}

	return instructors, nil
}
func (cr *CourseRepository) GetCategoryName(ctx context.Context) ([]domain.CategoryList, error) {
	query, args, err := sq.
		Select("cc.id", "cc.name", "COUNT(*) AS count").
		From("course_category AS cc").
		Join("courses AS c ON c.category_id = cc.id").
		Where(sq.Eq{"c.status": "published"}).
		Where("C.deleted_at IS NULL").
		GroupBy("cc.id", "cc.name").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := cr.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var categories []domain.CategoryList
	for rows.Next() {
		var category domain.CategoryList
		err := rows.Scan(&category.ID,
			&category.Name,
			&category.Count,
		)

		if err != nil {
			return nil, err
		}
		categories = append(categories, category)

	}

	return categories, nil

}

// func (cr *CourseRepository) GetCourseDetailsForStudent(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error) {

// 	query, args, err := sq.Select(
// 		"P.firstname",
// 		"P.lastname",
// 		"P.USER_ID",
// 		"P.PROFILE_PIC",
// 		"C.ID AS course_id",
// 		"C.TITLE",
// 		"C.LEVEL",
// 		"C.COVER_IMAGE",
// 		"c.description",
// 		"C.about_the_course",
// 		"C.prerequisites",
// 		"C.STATUS",
// 		"CAT.NAME AS category_name",
// 		"CH.ID AS chapter_id",
// 		"CH.TITLE AS chapter_title",
// 		"CH.DESCRIPTION AS chapter_description",
// 		"CH.CHAPTER_ORDER",
// 		"CH.STATUS AS chapter_status",
// 		"L.ID AS lesson_id",
// 		"L.LESSON_TYPE",
// 		"L.LESSON_ORDER",
// 		"V.ID",
// 		"V.TITLE AS video_title",
// 		"CASE WHEN L.PREVIEW = TRUE THEN V.VIDEO_URL ELSE NULL END AS VIDEO_URL",
// 		"PDF.ID",
// 		"PDF.TITLE AS pdf_title",
// 		"Q.ID AS QUIZ_ID",
// 		"Q.TITLE AS QUIZ_TITLE",
// 		"(SELECT COUNT(*) FROM CHAPTERS CH2 WHERE CH2.COURSE_ID = C.ID AND CH2.DELETED_AT IS NULL AND CH2.STATUS='published') AS total_chapter_count",
// 	).
// 		From("COURSES C").
// 		Join("USERS U ON U.ID = C.CREATED_BY AND U.DELETED_AT IS NULL").
// 		Join("PROFILE P ON P.USER_ID = U.ID AND P.DELETED_AT IS NULL").
// 		Join("COURSE_CATEGORY CAT ON CAT.ID = C.CATEGORY_ID").
// 		LeftJoin("CHAPTERS CH ON CH.COURSE_ID = C.ID AND CH.DELETED_AT IS NULL").
// 		LeftJoin("LESSONS L ON L.CHAPTER_ID = CH.ID AND L.DELETED_AT IS NULL").
// 		LeftJoin("VIDEOS V ON V.LESSON_ID = L.ID AND V.DELETED_AT IS NULL").
// 		LeftJoin("PDF PDF ON PDF.LESSON_ID = L.ID AND PDF.DELETED_AT IS NULL").
// 		LeftJoin("QUIZ Q ON Q.LESSON_ID = L.ID AND Q.DELETED_AT IS NULL").
// 		Where(sq.Eq{"C.ID": courseID}).
// 		Where(sq.Eq{"C.status": "published"}).
// 		Where(sq.Eq{"CH.status": "published"}).
// 		OrderBy("CH.CHAPTER_ORDER ASC", "L.LESSON_ORDER ASC").
// 		PlaceholderFormat(sq.Dollar).
// 		ToSql()

// 	if err != nil {
// 		return nil, err
// 	}

// 	rows, err := cr.DB.Query(ctx, query, args...)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer rows.Close()

// 	var courseDetail *domain.CourseDetailsForStudent

// 	chapterMap := make(map[uuid.UUID]*domain.ChapterAggregate)

// 	for rows.Next() {
// 		var (
// 			firstname           string
// 			lastname            string
// 			designation         sql.NullString
// 			createdBy           uuid.UUID
// 			courseID            uuid.UUID
// 			courseTitle         string
// 			courseLevel         string
// 			coverImage          string
// 			courseStatus        string
// 			courseDescription   string
// 			AboutTheCourse      []string
// 			coursePrerequisites []string
// 			categoryName        string
// 			chapterID           uuid.NullUUID
// 			chapterTitle        sql.NullString
// 			chapterDescription  sql.NullString
// 			chapterOrder        sql.NullInt16
// 			chapterStatus       sql.NullString
// 			lessonId            uuid.NullUUID
// 			lessonType          sql.NullString
// 			lessonOrder         sql.NullInt16
// 			videoID             uuid.NullUUID
// 			videoTitle          sql.NullString
// 			VideoUrl            sql.NullString
// 			pdfID               uuid.NullUUID
// 			pdfTitle            sql.NullString
// 			quizID              uuid.NullUUID
// 			quizTitle           sql.NullString
// 			count               int
// 		)

// 		// Scan the row into variables
// 		if err := rows.Scan(
// 			&firstname,
// 			&lastname,
// 			&designation,
// 			&createdBy,
// 			&courseID,
// 			&courseTitle,
// 			&courseLevel,
// 			&coverImage,
// 			&courseDescription,
// 			&AboutTheCourse,
// 			&coursePrerequisites,
// 			&courseStatus,
// 			&categoryName,
// 			&chapterID,
// 			&chapterTitle,
// 			&chapterDescription,
// 			&chapterOrder,
// 			&chapterStatus,
// 			&lessonId,
// 			&lessonType,
// 			&lessonOrder,
// 			&videoID,
// 			&videoTitle,
// 			&VideoUrl,
// 			&pdfID,
// 			&pdfTitle,
// 			&quizID,
// 			&quizTitle,
// 			&count,
// 		); err != nil {
// 			return nil, fmt.Errorf("failed to scan row: %w", err)
// 		}

// 		if courseDetail == nil {
// 			courseDetail = &domain.CourseDetailsForStudent{

// 				ChapterCount: count,

// 				Profile: &domain.Profile{
// 					FirstName:   firstname,
// 					LastName:    lastname,
// 					Designation: designation.String,
// 				},
// 				CourseAggegate: domain.CourseAggegate{
// 					Courses: domain.Courses{
// 						ID:                courseID,
// 						CreatedBy:         createdBy,
// 						CourseDescription: courseDescription,
// 						CourseTitle:       courseTitle,
// 						CourseLevel:       courseLevel,
// 						CoverImage:        coverImage,
// 						AboutTheCourse:    AboutTheCourse,
// 						Prerequisites:     coursePrerequisites,
// 						Status:            courseStatus,
// 					},
// 					CourseCategory: &domain.CourseCategory{
// 						Name: categoryName,
// 					},
// 				},
// 				Chapters: []domain.ChapterAggregate{},
// 			}

// 		}

// 		// If the chapter exists, append it to the chapters slice
// 		if chapterID.Valid {
// 			if _, exists := chapterMap[chapterID.UUID]; !exists {
// 				chapterMap[chapterID.UUID] = &domain.ChapterAggregate{

// 					Chapters: domain.Chapters{
// 						ID:          chapterID.UUID,
// 						CourseID:    courseID,
// 						Title:       chapterTitle.String,
// 						Description: chapterDescription.String,
// 						Status:      chapterStatus.String,
// 						Order:       int(chapterOrder.Int16),
// 					},
// 					Lessons: []domain.LessonAggregate{},
// 				}
// 			}
// 			if lessonId.Valid {
// 				if _, exists := chapterMap[chapterID.UUID]; exists {

// 					lessonAgg := domain.LessonAggregate{
// 						Lessons: domain.Lessons{
// 							ID:         lessonId.UUID,
// 							LessonType: lessonType.String,
// 							Order:      int(lessonOrder.Int16),
// 						},
// 					}

// 					if videoID.Valid {
// 						lessonAgg.Video = &domain.Video{
// 							Id:       videoID.UUID,
// 							Title:    videoTitle.String,
// 							VideoUrl: VideoUrl.String,
// 						}

// 					}
// 					if pdfID.Valid {
// 						lessonAgg.Pdf = &domain.Pdf{
// 							Id:    pdfID.UUID,
// 							Title: pdfTitle.String,
// 						}
// 					}
// 					if quizID.Valid {
// 						lessonAgg.Quiz = &domain.QuizAggregate{

// 							Quiz: domain.Quiz{
// 								Id:    quizID.UUID,
// 								Title: quizTitle.String,
// 							},
// 							Questions: nil,
// 						}
// 					}

// 					chapterMap[chapterID.UUID].Lessons = append(chapterMap[chapterID.UUID].Lessons, lessonAgg)

// 				}
// 			}

// 		}

// 	}

// 	if err = rows.Err(); err != nil {
// 		return nil, fmt.Errorf("row iteration error: %w", err)
// 	}

// 	if courseDetail == nil {
// 		return nil, fmt.Errorf("course not found or unauthorized")
// 	}

// 	for _, ch := range chapterMap {
// 		courseDetail.Chapters = append(courseDetail.Chapters, *ch)
// 	}

//		return courseDetail, nil
//	}
func (cr *CourseRepository) GetCourseDetailsForStudent(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error) {
	query, args, err := sq.Select(
		"P.FIRSTNAME",
		"P.LASTNAME",
		"P.USER_ID",
		"P.PROFILE_PIC",
		"P.BIO",
		"C.CREATED_BY",
		"C.PRICE",
		"C.PRICING_TYPE",
		"C.ID AS COURSE_ID",
		"C.TITLE",
		"C.LEVEL",
		"C.COVER_IMAGE",
		"C.DESCRIPTION",
		"C.ABOUT_THE_COURSE",
		"C.PREREQUISITES",
		"C.STATUS",
		"C.COURSE_DURATION",
		"CAT.NAME AS CATEGORY_NAME",
		"C.ENROLLED_STUDENT",
		"C.COURSE_RATING",
		"CH.ID AS CHAPTER_ID",
		"CH.TITLE AS CHAPTER_TITLE",
		"CH.DESCRIPTION AS CHAPTER_DESCRIPTION",
		"CH.CHAPTER_ORDER",
		"CH.STATUS AS CHAPTER_STATUS",
		"L.ID AS LESSON_ID",
		"L.LESSON_TYPE",
		"L.LESSON_ORDER",
		"L.Lesson_duration",
		"V.ID",
		"V.TITLE AS VIDEO_TITLE",
		"CASE WHEN L.PREVIEW = TRUE THEN V.VIDEO_URL ELSE NULL END AS VIDEO_URL",
		"CASE WHEN L.PREVIEW = TRUE THEN V.PLAYBACK_ID ELSE NULL END AS VIDEO_PLAYBACK_ID",
		"PDF.ID",
		"PDF.TITLE AS PDF_TITLE",
		"Q.ID AS QUIZ_ID",
		"Q.TITLE AS QUIZ_TITLE",
		`(
			SELECT COUNT(*)
			FROM CHAPTERS CH2
			WHERE CH2.COURSE_ID = C.ID
			AND CH2.DELETED_AT IS NULL
			AND CH2.STATUS = 'published'
		) AS TOTAL_CHAPTER_COUNT`,
		` (
        SELECT COUNT(*)
        FROM LESSONS L2
        WHERE L2.DELETED_AT IS NULL
          AND L2.CHAPTER_ID IN (
              SELECT CH3.ID 
              FROM CHAPTERS CH3
              WHERE CH3.COURSE_ID = C.ID
                AND CH3.DELETED_AT IS NULL
                AND CH3.STATUS = 'published'
          )
    ) AS TOTAL_LESSON_COUNT`,
	).
		From("COURSES C").
		Join("USERS U ON U.ID = C.CREATED_BY AND U.DELETED_AT IS NULL").
		Join("PROFILE P ON P.USER_ID = U.ID AND P.DELETED_AT IS NULL").
		Join("COURSE_CATEGORY CAT ON CAT.ID = C.CATEGORY_ID").
		LeftJoin("CHAPTERS CH ON CH.COURSE_ID = C.ID AND CH.DELETED_AT IS NULL").
		LeftJoin("LESSONS L ON L.CHAPTER_ID = CH.ID AND L.DELETED_AT IS NULL").
		LeftJoin("VIDEOS V ON V.LESSON_ID = L.ID AND V.DELETED_AT IS NULL").
		LeftJoin("PDF PDF ON PDF.LESSON_ID = L.ID AND PDF.DELETED_AT IS NULL").
		LeftJoin("QUIZ Q ON Q.LESSON_ID = L.ID AND Q.DELETED_AT IS NULL").
		Where(sq.Eq{"C.ID": courseID}).
		Where(sq.Eq{"C.STATUS": "published"}).
		Where(sq.Eq{"CH.STATUS": "published"}).
		OrderBy("CH.CHAPTER_ORDER ASC", "L.LESSON_ORDER ASC").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := cr.DB.Query(ctx, query, args...)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var courseDetail *domain.CourseDetailsForStudent
	chapterMap := make(map[uuid.UUID]*domain.ChapterAggregate)

	for rows.Next() {
		var (
			firstname           string
			lastname            string
			userID              uuid.UUID
			profilePic          sql.NullString
			bio                 sql.NullString
			createdBy           uuid.UUID
			price               sql.NullFloat64
			pricingType         sql.NullString
			courseIDVal         uuid.UUID
			courseTitle         string
			courseLevel         string
			coverImage          string
			courseDescription   string
			aboutTheCourse      []string
			coursePrerequisites []string
			courseStatus        string
			courseDuration      sql.NullString
			categoryName        string
			enrolledStudent     sql.NullInt64
			courseRating        sql.NullFloat64
			chapterID           uuid.NullUUID
			chapterTitle        sql.NullString
			chapterDescription  sql.NullString
			chapterOrder        sql.NullInt16
			chapterStatus       sql.NullString
			lessonID            uuid.NullUUID
			lessonType          sql.NullString
			lessonOrder         sql.NullInt16
			lessonDuration      sql.NullString
			videoID             uuid.NullUUID
			videoTitle          sql.NullString
			videoURL            sql.NullString
			videoPlayBackId     sql.NullString
			pdfID               uuid.NullUUID
			pdfTitle            sql.NullString
			quizID              uuid.NullUUID
			quizTitle           sql.NullString
			totalChapterCount   int
			totalLessonCount    int
		)

		if err := rows.Scan(
			&firstname,
			&lastname,
			&userID,
			&profilePic,
			&bio,
			&createdBy,
			&price,
			&pricingType,
			&courseIDVal,
			&courseTitle,
			&courseLevel,
			&coverImage,
			&courseDescription,
			&aboutTheCourse,
			&coursePrerequisites,
			&courseStatus,
			&courseDuration,
			&categoryName,
			&enrolledStudent,
			&courseRating,
			&chapterID,
			&chapterTitle,
			&chapterDescription,
			&chapterOrder,
			&chapterStatus,
			&lessonID,
			&lessonType,
			&lessonOrder,
			&lessonDuration,
			&videoID,
			&videoTitle,
			&videoURL,
			&videoPlayBackId,
			&pdfID,
			&pdfTitle,
			&quizID,
			&quizTitle,
			&totalChapterCount,
			&totalLessonCount,
		); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		if courseDetail == nil {
			courseDetail = &domain.CourseDetailsForStudent{
				ChapterCount: totalChapterCount,
				LessonCount:  totalLessonCount,
				Profile: &domain.Profile{
					FirstName:  firstname,
					LastName:   lastname,
					UserID:     userID,
					ProfilePic: profilePic.String,
					Bio:        bio.String,
				},
				CourseAggegate: domain.CourseAggegate{
					Courses: domain.Courses{
						CreatedBy:            createdBy,
						ID:                   courseIDVal,
						CourseTitle:          courseTitle,
						CourseLevel:          courseLevel,
						CoverImage:           coverImage,
						CourseDescription:    courseDescription,
						AboutTheCourse:       aboutTheCourse,
						Prerequisites:        coursePrerequisites,
						Status:               courseStatus,
						Duration:             courseDuration.String,
						EnrolledStudentCount: int(enrolledStudent.Int64),
						Rating:               courseRating.Float64,
						Price:                price.Float64,
						Pricing:              pricingType.String,
					},
					CourseCategory: &domain.CourseCategory{
						Name: categoryName,
					},
				},
				Chapters: []domain.ChapterAggregate{},
			}
		}

		if chapterID.Valid {
			if _, exists := chapterMap[chapterID.UUID]; !exists {
				chapterMap[chapterID.UUID] = &domain.ChapterAggregate{
					Chapters: domain.Chapters{
						ID:          chapterID.UUID,
						CourseID:    courseIDVal,
						Title:       chapterTitle.String,
						Description: chapterDescription.String,
						Status:      chapterStatus.String,
						Order:       int(chapterOrder.Int16),
					},
					Lessons: []domain.LessonAggregate{},
				}
			}

			if lessonID.Valid {
				lessonAgg := domain.LessonAggregate{
					Lessons: domain.Lessons{
						ID:         lessonID.UUID,
						LessonType: lessonType.String,
						Duration:   lessonDuration.String,
						Order:      int(lessonOrder.Int16),
					},
				}

				if videoID.Valid {
					lessonAgg.Video = &domain.Video{
						Id:         videoID.UUID,
						Title:      videoTitle.String,
						VideoUrl:   videoURL.String,
						PlaybackID: videoPlayBackId.String,
					}
				}
				if pdfID.Valid {
					lessonAgg.Pdf = &domain.Pdf{
						Id:    pdfID.UUID,
						Title: pdfTitle.String,
					}
				}
				if quizID.Valid {
					lessonAgg.Quiz = &domain.QuizAggregate{
						Quiz: domain.Quiz{
							Id:    quizID.UUID,
							Title: quizTitle.String,
						},
					}
				}

				chapterMap[chapterID.UUID].Lessons = append(chapterMap[chapterID.UUID].Lessons, lessonAgg)
			}
		}
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	if courseDetail == nil {
		return nil, fmt.Errorf("course not found or unauthorized")
	}

	for _, ch := range chapterMap {
		courseDetail.Chapters = append(courseDetail.Chapters, *ch)
	}

	return courseDetail, nil
}

func (cr *CourseRepository) GetCourseDetailsForEnrolledStudent(ctx context.Context, userId, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error) {

	args := []interface{}{
		userId,
		courseID,
	}

	query := ` WITH
	STUDENT_PROGRESS AS (
		SELECT
			ULP.LESSON_ID,
			ULP.IS_COMPLETED
		FROM
			ENROLLMENTS E
			LEFT JOIN USER_LESSON_PROGRESS ULP ON ULP.COURSE_ID = E.COURSE_ID
			AND ULP.USER_ID = E.USER_ID
		WHERE
			E.USER_ID = $1
			AND E.COURSE_ID = $2
	),
	COURSE_PROGRESS AS (
		SELECT
			UCP.COURSE_ID,
			UCP.LAST_VIEWED_LESSON_ID,
			UCP.PROGRESS_PERCENTAGE
		FROM
			ENROLLMENTS E
			LEFT JOIN USER_COURSE_PROGRESS UCP ON UCP.COURSE_ID = E.COURSE_ID
			AND UCP.USER_ID = E.USER_ID
		WHERE
			E.USER_ID = $1
			AND E.COURSE_ID = $2
	),
	INSTRUCTOR_INFO AS (
		SELECT
			U.ID AS CREATED_BY,
			P.FIRSTNAME AS INSTRUCTOR_FIRSTNAME,
			P.LASTNAME AS INSTRUCTOR_LASTNAME
		FROM
			USERS U
			JOIN PROFILE P ON P.USER_ID = U.ID
			AND P.DELETED_AT IS NULL
	),
	COURSE_DETAIL AS (
		SELECT
			C.ID AS COURSE_ID,
			C.TITLE,
			C.LEVEL,
			C.COVER_IMAGE,
			C.DESCRIPTION,
			C.ABOUT_THE_COURSE,
			C.PREREQUISITES,
			C.STATUS,
			CAT.NAME AS CATEGORY_NAME,
			CH.ID AS CHAPTER_ID,
			CH.TITLE AS CHAPTER_TITLE,
			CH.DESCRIPTION AS CHAPTER_DESCRIPTION,
			CH.CHAPTER_ORDER,
			CH.STATUS AS CHAPTER_STATUS,
			L.ID AS LESSON_ID,
			L.LESSON_TYPE,
			L.LESSON_ORDER,
			L.LESSON_DURATION,
			V.ID AS VIDEO,
			V.VIDEO_URL,
			V.TITLE AS VIDEO_TITLE,
			V.ASSET_ID,
			V.PLAYBACK_ID,
			PDF.ID AS PDF_ID,
			PDF.PDF_URL,
			PDF.TITLE AS PDF_TITLE,
			COUNT(CH.ID) OVER (
				PARTITION BY
					C.ID
			) AS TOTAL_CHAPTER_COUNT,
			C.CREATED_BY
		FROM
			COURSES C
			JOIN USERS U ON U.ID = C.CREATED_BY
			AND U.DELETED_AT IS NULL
			JOIN COURSE_CATEGORY CAT ON CAT.ID = C.CATEGORY_ID
			AND CAT.DELETED_AT IS NULL
			LEFT JOIN CHAPTERS CH ON CH.COURSE_ID = C.ID
			AND CH.DELETED_AT IS NULL
			AND CH.STATUS = 'published'
			LEFT JOIN LESSONS L ON L.CHAPTER_ID = CH.ID
			AND L.DELETED_AT IS NULL
			LEFT JOIN VIDEOS V ON V.LESSON_ID = L.ID
			AND V.DELETED_AT IS NULL
			LEFT JOIN PDF ON PDF.LESSON_ID = L.ID
			AND PDF.DELETED_AT IS NULL
		WHERE
			C.ID = $2
		ORDER BY
			CH.CHAPTER_ORDER,
			L.LESSON_ORDER
	),
	QUIZ_DETAIL AS (
		SELECT
			Q.LESSON_ID,
			Q.ID AS QUIZ_ID,
			Q.TITLE AS QUIZ_TITLE,
			Q.DESCRIPTION AS QUIZ_DESCRIPTION,
			JSON_AGG(
				JSON_BUILD_OBJECT(
					'id',
					QUES.ID,
					'title',
					QUES.TITLE,
					'type',
					QUES.TYPE,
					'answers',
					(
						SELECT
							JSON_AGG(JSON_BUILD_OBJECT('id', A.ID, 'answer', A.ANSWER))
						FROM
							ANSWER A
						WHERE
							A.QUESTION_ID = QUES.ID
							AND A.DELETED_AT IS NULL
					)
				)
			) FILTER (
				WHERE
					QUES.ID IS NOT NULL
			) AS QUESTIONS
		FROM
			QUIZ Q
			LEFT JOIN QUESTION QUES ON QUES.QUIZ_ID = Q.ID
			AND QUES.DELETED_AT IS NULL
		WHERE
			Q.DELETED_AT IS NULL
		GROUP BY
			Q.LESSON_ID,
			Q.ID,
			Q.TITLE,
			Q.DESCRIPTION
	)
SELECT
	I.*,
	SP.*,
	CP.LAST_VIEWED_LESSON_ID,
	CP.PROGRESS_PERCENTAGE,
	C.*,
	Q.*
FROM
	COURSE_DETAIL C
	JOIN INSTRUCTOR_INFO I ON I.CREATED_BY = C.CREATED_BY
	LEFT JOIN QUIZ_DETAIL Q ON Q.LESSON_ID = C.LESSON_ID
	LEFT JOIN STUDENT_PROGRESS SP ON SP.LESSON_ID = C.LESSON_ID
	LEFT JOIN COURSE_PROGRESS CP ON CP.COURSE_ID = C.COURSE_ID;
`

	rows, err := cr.DB.Query(ctx, query, args...)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chapterMap := make(map[uuid.UUID]*domain.ChapterAggregate)
	var courseDetail *domain.CourseDetailsForStudent
	lessonMap := make(map[uuid.UUID]*domain.LessonAggregate)

	for rows.Next() {
		var (
			instructorID          uuid.NullUUID
			firstname             string
			lastname              string
			courseID              uuid.UUID
			courseTitle           string
			courseLevel           string
			coverImage            string
			courseStatus          string
			courseDescription     string
			aboutTheCourse        []string
			prerequisites         []string
			categoryName          string
			chapterID             uuid.NullUUID
			chapterTitle          sql.NullString
			chapterDescription    sql.NullString
			chapterOrder          sql.NullInt16
			chapterStatus         sql.NullString
			lessonId              uuid.NullUUID
			lessonType            sql.NullString
			lessonOrder           sql.NullInt16
			lessonDuration        sql.NullString
			videoID               uuid.NullUUID
			videoUrl              sql.NullString
			videoTitle            sql.NullString
			assetID               sql.NullString
			playBackID            sql.NullString
			pdfID                 uuid.NullUUID
			pdfUrl                sql.NullString
			pdfTitle              sql.NullString
			count                 int
			createdBy             uuid.NullUUID
			last_viewed_lesson_id uuid.NullUUID
			progressPercent       sql.NullFloat64
			is_completed          sql.NullBool
			quizLessonID          uuid.NullUUID
			quizID                uuid.NullUUID
			quizTitle             sql.NullString
			quizDescription       sql.NullString
			questionsJson         []byte
		)

		if err := rows.Scan(
			&instructorID,
			&firstname,
			&lastname,
			&lessonId,
			&is_completed,
			&last_viewed_lesson_id,
			&progressPercent,
			&courseID,
			&courseTitle,
			&courseLevel,
			&coverImage,
			&courseDescription,
			&aboutTheCourse,
			&prerequisites,
			&courseStatus,
			&categoryName,
			&chapterID,
			&chapterTitle,
			&chapterDescription,
			&chapterOrder,
			&chapterStatus,
			&lessonId,
			&lessonType,
			&lessonOrder,
			&lessonDuration,
			&videoID,
			&videoUrl,
			&videoTitle,
			&assetID,
			&playBackID,
			&pdfID,
			&pdfUrl,
			&pdfTitle,
			&count,
			&createdBy,
			&quizLessonID,
			&quizID,
			&quizTitle,
			&quizDescription,
			&questionsJson,
		); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		if courseDetail == nil {
			courseDetail = &domain.CourseDetailsForStudent{
				Last_viewed_lesson_id: last_viewed_lesson_id.UUID,
				ProgressPercent:       progressPercent.Float64,
				ChapterCount:          count,
				Profile: &domain.Profile{
					FirstName: firstname,
					LastName:  lastname,
					UserID:    instructorID.UUID,
				},
				CourseAggegate: domain.CourseAggegate{
					Courses: domain.Courses{
						ID:                courseID,
						CourseTitle:       courseTitle,
						CourseLevel:       courseLevel,
						CoverImage:        coverImage,
						CourseDescription: courseDescription,
						AboutTheCourse:    aboutTheCourse,
						Prerequisites:     prerequisites,
						Status:            courseStatus,
					},
					CourseCategory: &domain.CourseCategory{
						Name: categoryName,
					},
				},
				Chapters: []domain.ChapterAggregate{},
			}
		}

		if chapterID.Valid {
			if _, exists := chapterMap[chapterID.UUID]; !exists {
				chapterMap[chapterID.UUID] = &domain.ChapterAggregate{
					Chapters: domain.Chapters{
						ID:          chapterID.UUID,
						CourseID:    courseID,
						Title:       chapterTitle.String,
						Description: chapterDescription.String,
						Status:      chapterStatus.String,
						Order:       int(chapterOrder.Int16),
					},
					Lessons: []domain.LessonAggregate{},
				}
			}
		}

		if lessonId.Valid {

			if _, exists := lessonMap[lessonId.UUID]; !exists {
				lessonAgg := domain.LessonAggregate{
					Lessons: domain.Lessons{
						ID:          lessonId.UUID,
						Duration:    lessonDuration.String,
						LessonType:  lessonType.String,
						Order:       int(lessonOrder.Int16),
						IsCompleted: is_completed.Bool,
					},
				}

				if videoID.Valid {
					lessonAgg.Video = &domain.Video{
						Id:         videoID.UUID,
						Title:      videoTitle.String,
						VideoUrl:   videoUrl.String,
						AssetID:    assetID.String,
						PlaybackID: playBackID.String,
					}
				}

				if pdfID.Valid {
					lessonAgg.Pdf = &domain.Pdf{
						Id:     pdfID.UUID,
						Title:  pdfTitle.String,
						PdfUrl: pdfUrl.String,
					}
				}

				if quizID.Valid && len(questionsJson) > 0 {
					var questions []struct {
						QuestionID uuid.UUID `json:"id"`
						Title      string    `json:"title"`
						Type       string    `json:"type"`
						Answers    []struct {
							AnswerID uuid.UUID `json:"id"`
							Answer   string    `json:"answer"`
						} `json:"answers"`
					}

					if err := json.Unmarshal(questionsJson, &questions); err != nil {
						return nil, fmt.Errorf("failed to unmarshal questions: %w", err)
					}

					quizAgg := domain.QuizAggregate{
						Quiz: domain.Quiz{
							Id:          quizID.UUID,
							Title:       quizTitle.String,
							Description: quizDescription.String,
						},
						Questions: make([]domain.QuestionAggregate, 0, len(questions)),
					}

					for _, q := range questions {
						question := domain.QuestionAggregate{
							Question: domain.Question{
								Id:    q.QuestionID,
								Title: q.Title,
								Type:  q.Type,
							},
							Answers: make([]domain.Answer, 0, len(q.Answers)),
						}

						for _, a := range q.Answers {
							question.Answers = append(question.Answers, domain.Answer{
								Id:     a.AnswerID,
								Answer: a.Answer,
							})
						}

						quizAgg.Questions = append(quizAgg.Questions, question)
					}

					lessonAgg.Quiz = &quizAgg
				}

				lessonMap[lessonId.UUID] = &lessonAgg

				if chapterID.Valid {
					chapterMap[chapterID.UUID].Lessons = append(chapterMap[chapterID.UUID].Lessons, lessonAgg)
				}
			}
		}
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	if courseDetail == nil {
		return nil, fmt.Errorf("course not found or unauthorized")
	}

	for _, ch := range chapterMap {
		courseDetail.Chapters = append(courseDetail.Chapters, *ch)
	}

	return courseDetail, nil
}
func (cr *CourseRepository) GetCourseDetailsForAdmin(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForAdmin, error) {

	args := []interface{}{

		courseID,
	}

	query := `
WITH
INSTRUCTOR_INFO AS (
    SELECT
        U.ID AS CREATED_BY,
        P.FIRSTNAME AS INSTRUCTOR_FIRSTNAME,
        P.LASTNAME AS INSTRUCTOR_LASTNAME
    FROM USERS U
    JOIN PROFILE P ON P.USER_ID = U.ID
    AND P.DELETED_AT IS NULL
),
COURSE_DETAIL AS (
    SELECT
        C.ID AS COURSE_ID,
        C.TITLE,
        C.LEVEL,
        C.COVER_IMAGE,
        C.DESCRIPTION,
        C.ABOUT_THE_COURSE,
        C.PREREQUISITES,
        C.STATUS,
		C.CREATED_BY,
		C.PRICE,   
		C.COURSE_DURATION,
		C.UPDATED_AT,
        CAT.NAME AS CATEGORY_NAME,
        CH.ID AS CHAPTER_ID,
        CH.TITLE AS CHAPTER_TITLE,
        CH.DESCRIPTION AS CHAPTER_DESCRIPTION,
        CH.CHAPTER_ORDER,
        CH.STATUS AS CHAPTER_STATUS,
        L.ID AS LESSON_ID,
        L.LESSON_TYPE,
        L.LESSON_ORDER,
        L.LESSON_DURATION,
        V.ID AS VIDEO_ID,
        V.TITLE AS VIDEO_TITLE,
        V.VIDEO_URL,
		V.PLAYBACK_ID,
        PDF.ID AS PDF_ID,
        PDF.TITLE AS PDF_TITLE,
        PDF.PDF_URL
    FROM COURSES C
    JOIN USERS U ON U.ID = C.CREATED_BY AND U.DELETED_AT IS NULL
    JOIN COURSE_CATEGORY CAT ON CAT.ID = C.CATEGORY_ID AND CAT.DELETED_AT IS NULL
    LEFT JOIN CHAPTERS CH ON CH.COURSE_ID = C.ID AND CH.DELETED_AT IS NULL AND CH.STATUS = 'published'
    LEFT JOIN LESSONS L ON L.CHAPTER_ID = CH.ID AND L.DELETED_AT IS NULL
    LEFT JOIN VIDEOS V ON V.LESSON_ID = L.ID AND V.DELETED_AT IS NULL
    LEFT JOIN PDF ON PDF.LESSON_ID = L.ID AND PDF.DELETED_AT IS NULL
    WHERE C.ID = $1
    ORDER BY CH.CHAPTER_ORDER, L.LESSON_ORDER
),
QUIZ_DETAIL AS (
    SELECT
        Q.LESSON_ID,
        Q.ID AS QUIZ_ID,
        Q.TITLE AS QUIZ_TITLE,
        Q.DESCRIPTION AS QUIZ_DESCRIPTION,
        JSON_AGG(
            JSON_BUILD_OBJECT(
                'id', QUES.ID,
                'title', QUES.TITLE,
                'type', QUES.TYPE,
                'answers', (
                    SELECT JSON_AGG(JSON_BUILD_OBJECT('id', A.ID, 'answer', A.ANSWER))
                    FROM ANSWER A
                    WHERE A.QUESTION_ID = QUES.ID AND A.DELETED_AT IS NULL
                )
            )
        ) FILTER (WHERE QUES.ID IS NOT NULL) AS QUESTIONS
    FROM QUIZ Q
    LEFT JOIN QUESTION QUES ON QUES.QUIZ_ID = Q.ID AND QUES.DELETED_AT IS NULL
    WHERE Q.DELETED_AT IS NULL
    GROUP BY Q.LESSON_ID, Q.ID, Q.TITLE, Q.DESCRIPTION
),
TOTAL_CHAPTER_COUNT AS (
    SELECT 
        C.ID AS COURSE_ID,
        COUNT(*) AS TOTAL_CHAPTERS
    FROM COURSES C
    JOIN CHAPTERS CH2 ON CH2.COURSE_ID = C.ID
    WHERE CH2.DELETED_AT IS NULL
      AND CH2.STATUS = 'published'
    GROUP BY C.ID
),
TOTAL_LESSON_COUNT AS (
    SELECT 
        C.ID AS COURSE_ID,
        COUNT(*) AS TOTAL_LESSONS
    FROM COURSES C
    JOIN CHAPTERS CH3 ON CH3.COURSE_ID = C.ID 
                     AND CH3.DELETED_AT IS NULL
                     AND CH3.STATUS = 'published'
    JOIN LESSONS L2 ON L2.CHAPTER_ID = CH3.ID
                    AND L2.DELETED_AT IS NULL
    GROUP BY C.ID
)
SELECT
    I.CREATED_BY,
    I.INSTRUCTOR_FIRSTNAME,
    I.INSTRUCTOR_LASTNAME,
    C.*,
    Q.QUIZ_ID,
    Q.QUIZ_TITLE,
    Q.QUIZ_DESCRIPTION,
    Q.QUESTIONS,
    TCC.TOTAL_CHAPTERS,
    TLC.TOTAL_LESSONS
FROM COURSE_DETAIL C
JOIN INSTRUCTOR_INFO I ON I.CREATED_BY = C.CREATED_BY
LEFT JOIN QUIZ_DETAIL Q ON Q.LESSON_ID = C.LESSON_ID
LEFT JOIN TOTAL_CHAPTER_COUNT TCC ON TCC.COURSE_ID = C.COURSE_ID
LEFT JOIN TOTAL_LESSON_COUNT TLC ON TLC.COURSE_ID = C.COURSE_ID;
`

	rows, err := cr.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	courseMap := make(map[uuid.UUID]*domain.CourseDetailsForAdmin)
	chapterMap := make(map[uuid.UUID]*domain.ChapterAggregate)
	lessonMap := make(map[uuid.UUID]*domain.LessonAggregate)

	var courseDetail *domain.CourseDetailsForAdmin

	for rows.Next() {
		var (
			instructorID       uuid.UUID
			firstname          string
			lastname           string
			cID                uuid.UUID
			courseTitle        string
			courseLevel        string
			coverImage         string
			courseDescription  string
			aboutTheCourse     []string
			prerequisites      []string
			price              sql.NullFloat64
			duration           sql.NullString
			updatedAt          sql.NullTime
			courseStatus       string
			categoryName       string
			chapterID          uuid.NullUUID
			chapterTitle       sql.NullString
			chapterDescription sql.NullString
			chapterOrder       sql.NullInt16
			chapterStatus      sql.NullString
			lessonId           uuid.NullUUID
			lessonType         sql.NullString
			lessonOrder        sql.NullInt16
			lessonDuration     sql.NullString
			videoID            uuid.NullUUID
			videoTitle         sql.NullString
			videoUrl           sql.NullString
			videoPlaybackID    sql.NullString
			pdfID              uuid.NullUUID
			pdfTitle           sql.NullString
			pdfUrl             sql.NullString
			quizID             uuid.NullUUID
			quizTitle          sql.NullString
			quizDescription    sql.NullString
			questionsJson      []byte
			chapterCount       sql.NullInt16
			lessonCount        sql.NullInt16
		)

		if err := rows.Scan(
			&instructorID,
			&firstname,
			&lastname,
			&cID,
			&courseTitle,
			&courseLevel,
			&coverImage,
			&courseDescription,
			&aboutTheCourse,
			&prerequisites,
			&courseStatus,
			&instructorID,
			&price,
			&duration,
			&updatedAt,
			&categoryName,
			&chapterID,
			&chapterTitle,
			&chapterDescription,
			&chapterOrder,
			&chapterStatus,
			&lessonId,
			&lessonType,
			&lessonOrder,
			&lessonDuration,
			&videoID,
			&videoTitle,
			&videoUrl,
			&videoPlaybackID,
			&pdfID,
			&pdfTitle,
			&pdfUrl,
			&quizID,
			&quizTitle,
			&quizDescription,
			&questionsJson,
			&chapterCount,
			&lessonCount,
		); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		// init course only once
		if courseDetail == nil {
			courseDetail = &domain.CourseDetailsForAdmin{
				CourseAggegate: domain.CourseAggegate{
					Courses: domain.Courses{
						ID:                cID,
						CourseTitle:       courseTitle,
						CourseLevel:       courseLevel,
						CoverImage:        coverImage,
						CourseDescription: courseDescription,
						AboutTheCourse:    aboutTheCourse,
						Prerequisites:     prerequisites,
						Status:            courseStatus,
						Price:             price.Float64,
						Duration:          duration.String,
						UpdatedAt:         updatedAt.Time,
					},
					CourseCategory: &domain.CourseCategory{Name: categoryName},
				},
				User: &domain.User{
					ID: instructorID,
				},
				Profile: &domain.Profile{
					UserID:    instructorID,
					FirstName: firstname,
					LastName:  lastname,
				},
				Chapters: []domain.ChapterAggregate{},
			}
			courseMap[cID] = courseDetail
		}

		//lesson and chapter counts
		if chapterCount.Valid {
			courseDetail.ChapterCount = int(chapterCount.Int16)
		}

		if lessonCount.Valid {
			courseDetail.LessonCount = int(lessonCount.Int16)
		}

		// chapters
		if chapterID.Valid {
			if _, exists := chapterMap[chapterID.UUID]; !exists {
				chapterMap[chapterID.UUID] = &domain.ChapterAggregate{
					Chapters: domain.Chapters{
						ID:          chapterID.UUID,
						CourseID:    cID,
						Title:       chapterTitle.String,
						Description: chapterDescription.String,
						Status:      chapterStatus.String,
						Order:       int(chapterOrder.Int16),
					},
					Lessons: []domain.LessonAggregate{},
				}
			}
		}

		// lessons
		if lessonId.Valid {
			if _, exists := lessonMap[lessonId.UUID]; !exists {
				lessonAgg := domain.LessonAggregate{
					Lessons: domain.Lessons{
						ID:         lessonId.UUID,
						Duration:   lessonDuration.String,
						LessonType: lessonType.String,
						Order:      int(lessonOrder.Int16),
					},
				}

				if videoID.Valid {
					lessonAgg.Video = &domain.Video{
						Id:         videoID.UUID,
						Title:      videoTitle.String,
						VideoUrl:   videoUrl.String,
						PlaybackID: videoPlaybackID.String,
					}
				}

				if pdfID.Valid {
					lessonAgg.Pdf = &domain.Pdf{
						Id:     pdfID.UUID,
						Title:  pdfTitle.String,
						PdfUrl: pdfUrl.String,
					}
				}

				if quizID.Valid && len(questionsJson) > 0 {
					var questions []struct {
						QuestionID uuid.UUID `json:"id"`
						Title      string    `json:"title"`
						Type       string    `json:"type"`
						Answers    []struct {
							AnswerID uuid.UUID `json:"id"`
							Answer   string    `json:"answer"`
						} `json:"answers"`
					}

					if err := json.Unmarshal(questionsJson, &questions); err != nil {
						return nil, fmt.Errorf("failed to unmarshal questions: %w", err)
					}

					quizAgg := domain.QuizAggregate{
						Quiz: domain.Quiz{
							Id:          quizID.UUID,
							Title:       quizTitle.String,
							Description: quizDescription.String,
						},
						Questions: make([]domain.QuestionAggregate, 0, len(questions)),
					}

					for _, q := range questions {
						question := domain.QuestionAggregate{
							Question: domain.Question{
								Id:    q.QuestionID,
								Title: q.Title,
								Type:  q.Type,
							},
							Answers: make([]domain.Answer, 0, len(q.Answers)),
						}
						for _, a := range q.Answers {
							question.Answers = append(question.Answers, domain.Answer{
								Id:     a.AnswerID,
								Answer: a.Answer,
							})
						}
						quizAgg.Questions = append(quizAgg.Questions, question)
					}
					lessonAgg.Quiz = &quizAgg
				}

				lessonMap[lessonId.UUID] = &lessonAgg

				if chapterID.Valid {
					chapterMap[chapterID.UUID].Lessons = append(chapterMap[chapterID.UUID].Lessons, lessonAgg)
				}
			}
		}
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	if courseDetail == nil {
		return nil, fmt.Errorf("course not found")
	}

	for _, ch := range chapterMap {
		courseDetail.Chapters = append(courseDetail.Chapters, *ch)
	}

	return courseDetail, nil
}

func (cr *CourseRepository) GetChapterCount(ctx context.Context, course_id uuid.UUID) (int, error) {

	query, args, err := sq.
		Select("count(*)").
		From("chapters as ch").
		Where(sq.Eq{"course_id": course_id}).
		Where(sq.Eq{"status": "published"}).
		Where("ch.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, fmt.Errorf("failed to build query: %w", err)
	}

	var count int
	err = cr.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to execute query: %w", err)
	}

	// Return the count
	return count, nil
}

func (cr *CourseRepository) GetOneCourse(ctx context.Context, courseID uuid.UUID) (*domain.CourseList, error) {
	var rating, price sql.NullString

	query, args, err := sq.
		Select(
			`c.id`,
			`c.title`,
			`c.price`,
			`c.cover_image`,
			`c.course_rating`,
			`CC.NAME`,
		).From("courses AS c").
		LeftJoin("Course_Category AS CC ON CC.id = C.category_id").
		LeftJoin("users AS u ON u.id=c.created_by").
		LeftJoin("profile AS p ON p.user_id = u.id").
		Where(sq.Eq{"c.status": "published"}).
		Where(sq.Eq{"c.id": courseID}).
		Where("c.deleted_at is NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, errors.New("error creating the query")
	}

	var CourseList domain.CourseList
	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&CourseList.ID,
		&CourseList.CourseTitle,
		&price,
		&CourseList.CoverImage,
		&rating,
		&CourseList.Category,
	)
	if err != nil {
		return nil, err
	}
	return &CourseList, nil

}

func (cr *CourseRepository) GetCoursePrice(ctx context.Context, courseID uuid.UUID) (*float64, error) {
	var price sql.NullFloat64

	query, args, err := sq.
		Select(`c.price`).
		From("courses AS c").
		Where(sq.Eq{"c.id": courseID}).
		Where("c.deleted_at is NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return nil, errors.New("error creating the query")
	}

	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&price,
	)
	if err != nil {
		return nil, err
	}
	return &price.Float64, nil

}

func (cr *CourseRepository) GetCoursePricingType(ctx context.Context, courseID uuid.UUID) (*string, error) {
	var pricingType sql.NullString

	query, args, err := sq.
		Select(`c.pricing_type`).
		From("courses AS c").
		Where(sq.Eq{"c.id": courseID}).
		Where("c.deleted_at is NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return nil, errors.New("error creating the query")
	}

	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&pricingType,
	)
	if err != nil {
		return nil, err
	}
	return &pricingType.String, nil

}

func (cr *CourseRepository) GetLessondurationsFromCourseID(ctx context.Context, courseID uuid.UUID) ([]*string, error) {
	query, args, err := sq.
		Select("L.LESSON_DURATION").
		From("LESSONS L").
		LeftJoin("CHAPTERS CH ON CH.ID = L.CHAPTER_ID").
		LeftJoin("COURSES C ON C.ID = CH.COURSE_ID").
		Where(sq.Eq{"c.id": courseID}).
		Where("c.deleted_at is NULL").
		Where("l.deleted_at is NULL").
		Where("l.quiz_id is NULL").
		Where("ch.deleted_at is NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, errors.New("error creating the query")
	}
	rows, err := cr.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var durations []*string

	for rows.Next() {
		var duration *string
		if err := rows.Scan(&duration); err != nil {
			return nil, err
		}
		durations = append(durations, duration)
	}
	return durations, nil
}

func (cr *CourseRepository) UpdateEnrolledStudents(ctx context.Context, courseID uuid.UUID) error {
	query, args, err := sq.
		Update("courses").
		Set("enrolled_student", sq.Expr("COALESCE(enrolled_student, 0) + 1")).
		Where(sq.Eq{"id": courseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}

	_, err = cr.DB.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *CourseRepository) GetLanguages(ctx context.Context) ([]*domain.Language, error) {
	query, args, err := sq.
		Select("id", "name").
		From("language").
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

	var langs []*domain.Language
	for rows.Next() {
		var l domain.Language
		if err := rows.Scan(
			&l.ID,
			&l.Name); err != nil {
			return nil, err
		}
		langs = append(langs, &l)
	}

	return langs, nil
}

func (r *CourseRepository) GetCourseCategories(ctx context.Context) ([]*domain.CourseCategory, error) {
	query, args, err := sq.
		Select("id", "name").
		From("course_category").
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

	var cats []*domain.CourseCategory
	for rows.Next() {
		var c domain.CourseCategory
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		cats = append(cats, &c)
	}

	return cats, nil
}
func (cr *CourseRepository) GetCourseDurationFromCourseID(ctx context.Context, courseID uuid.UUID) (string, error) {
	query, args, err := sq.
		Select("course_duration").
		From("courses").
		Where(sq.Eq{"id": courseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return "", fmt.Errorf("failed to build SQL: %w", err)
	}

	var duration string
	err = cr.DB.QueryRow(ctx, query, args...).Scan(&duration)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", fmt.Errorf("failed to fetch course duration: %w", err)
	}

	return duration, nil
}
func (r *CourseRepository) GetInstructorStats(ctx context.Context, courseID uuid.UUID) (*domain.Instructor, error) {

	query := `
	SELECT
		COUNT(*) AS count_of_total_courses,
		COALESCE(SUM(enrolled_student), 0) AS total_enrolled_students,
		IP.instructor_rating
	FROM
		courses C
		JOIN users U ON U.id = C.created_by
		JOIN profile P ON P.user_id = U.id
		JOIN instructor_profile IP ON IP.profile_id = P.id
	WHERE
		C.created_by = (
			SELECT created_by FROM courses WHERE id = $1
		)
		AND C.status = 'published'
	GROUP BY
		IP.instructor_rating;
	`

	var insRating sql.NullFloat64
	var stats domain.Instructor

	err := r.DB.QueryRow(ctx, query, courseID).Scan(
		&stats.TotalCourses,
		&stats.TotalEnrolledStudents,
		&insRating,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	if insRating.Valid {
		stats.InstructorRating = insRating.Float64
	}

	return &stats, nil
}
func (r *CourseRepository) CountCourseRatingSubmissions(ctx context.Context, courseID uuid.UUID) (int64, error) {

	var count sql.NullInt64
	query, args, err := sq.
		Select("COUNT(*)").
		From("course_rating").
		Where(
			sq.Eq{
				"course_id": courseID,
			},
		).
		Where("rating_token IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, fmt.Errorf("failed to build SQL: %w", err)
	}

	var result int64
	err = r.DB.QueryRow(ctx, query, args...).Scan(&count)
	if count.Valid {
		result = count.Int64
	}
	if err != nil {
		return 0, fmt.Errorf("failed to execute query: %w", err)
	}

	return result, nil
}

func (r *CourseRepository) GetCourseReviews(ctx context.Context, courseID uuid.UUID) ([]*domain.Review, error) {
	var profile_pic sql.NullString
	query, args, err := sq.
		Select(
			"P.PROFILE_PIC",
			"P.FIRSTNAME",
			"P.LASTNAME",
			"R.OVERALL",
			"R.CREATED_AT",
			"R.COURSE_COMMENT",
		).
		From("COURSE_RATING R").
		LeftJoin("PROFILE P ON P.USER_ID = R.USER_ID").
		Where(sq.Eq{"R.COURSE_ID": courseID}).
		Limit(5).
		OrderBy("R.CREATED_AT DESC").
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

	var reviews []*domain.Review
	for rows.Next() {
		var review domain.Review
		err := rows.Scan(
			&profile_pic,
			&review.FirstName,
			&review.LastName,
			&review.Overall,
			&review.CreatedAt,
			&review.Comment,
		)
		if profile_pic.Valid {
			review.ProfilePic = profile_pic.String
		}
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		reviews = append(reviews, &review)
	}

	return reviews, nil
}
func (r *CourseRepository) GetCountOfPendingReviewCourses(ctx context.Context) (int, error) {
	query, args, err := sq.
		Select("COUNT(*)").
		From("COURSES c").
		LeftJoin("PROFILE P ON P.USER_ID = C.CREATED_BY").
		LeftJoin("COURSE_CATEGORY CC ON CC.ID = C.CATEGORY_ID").
		LeftJoin("INSTRUCTOR_PROFILE IP ON IP.PROFILE_ID = P.ID").
		Where(sq.Expr("C.STATUS IN ('pending_review', 'rejected','published')")).
		Where(sq.Expr("IP.IS_VERIFIED = TRUE")).
		Where(sq.Expr("C.DELETED_AT IS NULL")).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return 0, err
	}

	var count int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
func (r *CourseRepository) GetTotalEnrollments(ctx context.Context, instructorID uuid.UUID) (int, error) {

	query, args, err := sq.
		Select("COUNT(ucp.user_id)").
		From("USER_COURSE_PROGRESS ucp").
		LeftJoin("COURSES c ON c.ID = ucp.COURSE_ID").
		Where(sq.Eq{"c.CREATED_BY": instructorID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, err
	}

	var count int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
func (r *CourseRepository) GetNotStartedCount(ctx context.Context, instructorID uuid.UUID) (int, error) {

	query, args, err := sq.
		Select("COUNT(ucp.user_id)").
		From("USER_COURSE_PROGRESS ucp").
		LeftJoin("COURSES c ON c.ID = ucp.COURSE_ID").
		Where(sq.Eq{"c.CREATED_BY": instructorID}).
		Where(sq.Eq{"ucp.PROGRESS_PERCENTAGE": 0}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	fmt.Println(query)

	if err != nil {
		return 0, err
	}

	var count int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
func (r *CourseRepository) GetInProgressCount(ctx context.Context, instructorID uuid.UUID) (int, error) {

	query, args, err := sq.
		Select("COUNT(ucp.user_id)").
		From("USER_COURSE_PROGRESS ucp").
		LeftJoin("COURSES c ON c.ID = ucp.COURSE_ID").
		Where(sq.Eq{"c.CREATED_BY": instructorID}).
		Where(sq.Expr("ucp.PROGRESS_PERCENTAGE > 0 AND ucp.PROGRESS_PERCENTAGE < 100")).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	fmt.Println(query)

	if err != nil {
		return 0, err
	}

	var count int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
func (r *CourseRepository) GetCompletedCount(ctx context.Context, instructorID uuid.UUID) (int, error) {

	query, args, err := sq.
		Select("COUNT(ucp.user_id)").
		From("USER_COURSE_PROGRESS ucp").
		LeftJoin("COURSES c ON c.ID = ucp.COURSE_ID").
		Where(sq.Eq{"c.CREATED_BY": instructorID}).
		Where(sq.Eq{"ucp.PROGRESS_PERCENTAGE": 100}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	fmt.Println(query)

	if err != nil {
		return 0, err
	}

	var count int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
func (r *CourseRepository) GetActiveStudentCount(ctx context.Context, instructorID uuid.UUID) (int, error) {

	query, args, err := sq.
		Select("COUNT(distinct user_id) AS completed_last_7_days").
		From("user_lesson_progress ulp").
		LeftJoin("courses c ON c.id = ulp.course_id").
		Where("ulp.completed_at >= NOW() - INTERVAL '7 days'").
		Where(sq.Eq{"c.created_by": instructorID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, err
	}

	var count int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *CourseRepository) GetCourseProgressStatsForStudent(ctx context.Context, studentID uuid.UUID) (*domain.CourseProgressStatsForStudent, error) {

	query := `
	SELECT
		COUNT(*) FILTER (
			WHERE ucp.user_id = $1
			AND ucp.progress_percentage = 100
		) AS completed_courses_count,

		COUNT(*) FILTER (
			WHERE ucp.user_id = $1
			AND ucp.progress_percentage = 0
		) AS yet_to_start_courses_count,

		COUNT(*) FILTER (
			WHERE ucp.user_id = $1
			AND ucp.progress_percentage > 0
			AND ucp.progress_percentage < 100
		) AS in_progress_courses_count,

		COUNT(*) FILTER (
			WHERE ucp.user_id = $1
		) AS enrolled_courses
	FROM user_course_progress ucp;
	`

	row := r.DB.QueryRow(ctx, query, studentID)

	var stats domain.CourseProgressStatsForStudent

	err := row.Scan(
		&stats.Completed,
		&stats.YetToStart,
		&stats.InProgress,
		&stats.Enrolled,
	)
	if err != nil {
		return nil, err
	}

	return &stats, nil
}
