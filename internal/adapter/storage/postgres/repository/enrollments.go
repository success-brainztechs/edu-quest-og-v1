package repository

import (
	"context"
	"database/sql"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"

	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type EnrollmentRepository struct {
	DB *postgres.DB
}

func NewEnrollmentRepository(db *postgres.DB) *EnrollmentRepository {
	return &EnrollmentRepository{DB: db}
}

func (er *EnrollmentRepository) InsertEnrolledStudent(ctx context.Context, enrolledstudent *domain.Enrollments, courseProgress *domain.UserCourseProgress) (*domain.Enrollments, *domain.UserCourseProgress, error) {

	tx, err := er.DB.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)
	enrollmentquery, enrollmentargs, err := sq.
		Insert("enrollments").
		Columns("id", "course_id", "user_id", "created_at", "updated_at").
		Values(enrolledstudent.ID, enrolledstudent.CourseID, enrolledstudent.UserID, time.Now(), time.Now()).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, nil, err

	}

	err = er.DB.QueryRow(ctx, enrollmentquery, enrollmentargs...).Scan(&enrolledstudent.ID)
	if err != nil {
		return nil, nil, err
	}
	progressQuery, progressArgs, err := sq.
		Insert("user_course_progress").
		Columns("id", "user_id", "course_id", "progress_percentage", "is_completed", "last_accessed_at", "created_at", "updated_at").
		Values(courseProgress.Id, courseProgress.UserId, courseProgress.CourseID, courseProgress.ProgressPercentage, "false", time.Now(), time.Now(), time.Now()).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, nil, err
	}

	err = tx.QueryRow(ctx, progressQuery, progressArgs...).Scan(&courseProgress.Id)
	if err != nil {
		return nil, nil, err
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		return nil, nil, err
	}

	return enrolledstudent, courseProgress, nil

}

func (er *EnrollmentRepository) GetEnrolledStudentIDByCourseId(ctx context.Context, CourseId uuid.UUID, userID uuid.UUID) (bool, error) {

	query, _, err := sq.
		Select("EXISTS(SELECT 1 FROM enrollments  WHERE course_id = ? AND user_id = ? AND deleted_at IS NULL)").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return false, err
	}
	var exists bool
	err = er.DB.QueryRow(ctx, query, CourseId, userID).Scan(&exists)

	return exists, err
}
func (er *EnrollmentRepository) GetEnrollmentIdByCourseIdAndUserID(ctx context.Context, CourseId uuid.UUID, userID uuid.UUID) (uuid.UUID, error) {

	query, args, err := sq.
		Select("id").
		From("enrollments").
		Where(sq.Eq{"course_id": CourseId}).
		Where(sq.Eq{"user_id": userID}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, err
	}
	var enrollmentID uuid.UUID
	err = er.DB.QueryRow(ctx, query, args...).Scan(&enrollmentID)
	if err != nil {
		return uuid.Nil, err
	}
	return enrollmentID, nil

}

func (er *EnrollmentRepository) GetCourseListOfEnrolledCourses(ctx context.Context, userID uuid.UUID, page, size uint64, filter string) ([]*domain.CourseListForEnrolledStudent, int, error) {
	var rating, price sql.NullFloat64
	var progressPercent sql.NullFloat64
	var totalCount int

	query := sq.
		Select(
			"CONCAT(p.firstname, ' ', p.lastname) AS full_name",
			"c.id",
			"c.title",
			"c.price",
			"c.course_rating",
			"cc.name",
			"c.cover_image",
			"cat.name AS category_name",
			"ucp.progress_percentage",
			"e.created_at",
			"ucp.is_completed",
			"COUNT(l.id) AS lesson_count",
			"COUNT(*) OVER () AS total_count",
		).
		From("enrollments AS e").
		Join("courses AS c ON c.id = e.course_id").
		Join("course_category AS cat ON cat.id = c.category_id").
		LeftJoin("user_course_progress AS ucp ON ucp.course_id = e.course_id AND ucp.user_id = e.user_id").
		LeftJoin("chapters AS ch ON ch.course_id = c.id").
		LeftJoin("lessons AS l ON l.chapter_id = ch.id").
		LeftJoin("course_category AS cc ON cc.id = c.category_id").
		LeftJoin("users AS u ON u.id = c.created_by").
		LeftJoin("profile AS p ON p.user_id = u.id").
		Where(sq.Eq{"e.user_id": userID}).
		Where("p.deleted_at IS NULL").
		GroupBy(
			"e.user_id",
			"c.id",
			"c.course_rating",
			"p.id",
			"cc.id",
			"ucp.progress_percentage",
			"cat.name",
			"e.created_at",
			"ucp.is_completed",
		).
		OrderBy("c.created_at DESC").
		Limit(size).
		Offset((page - 1) * size)

	if filter == "active" {
		query = query.Where("ucp.last_accessed_at >= NOW() - INTERVAL '5 hours'")
	}
	if filter == "completed" {
		query = query.Where("ucp.is_completed = true")
	}

	sqlQuery, args, err := query.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, 0, err
	}

	rows, err := er.DB.Query(ctx, sqlQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var courseList []*domain.CourseListForEnrolledStudent

	for rows.Next() {
		var course domain.CourseListForEnrolledStudent
		var lessonCount int
		var categoryName sql.NullString
		var isCompleted sql.NullBool

		err := rows.Scan(
			&course.Profile,
			&course.ID,
			&course.CourseTitle,
			&price,
			&rating,
			&course.Category,
			&course.CoverImage,
			&categoryName,
			&progressPercent,
			&course.CreatedAt,
			&isCompleted,
			&lessonCount,
			&totalCount,
		)
		if err != nil {
			return nil, 0, err
		}
		if progressPercent.Valid {
			course.ProgressPercent = progressPercent.Float64
		}
		if price.Valid {
			course.Price = price.Float64
		}
		if rating.Valid {
			course.Rating = rating.Float64
		}

		courseList = append(courseList, &course)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return courseList, totalCount, nil
}

func (er *EnrollmentRepository) GetCountOfCompeltedCourse(ctx context.Context, userId uuid.UUID) (int, error) {
	var count int
	query, args, err := sq.
		Select("Count(*)").
		From("USER_COURSE_PROGRESS").
		Where(sq.Eq{"user_id": userId}).
		Where("IS_COMPLETED = TRUE").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return 0, err
	}

	err = er.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil

}

func (er *EnrollmentRepository) GetCountOfEnrolledCourse(ctx context.Context, userId uuid.UUID) (int, error) {
	var count int
	query, args, err := sq.
		Select("Count(*)").
		From("ENROLLMENTS").
		Where(sq.Eq{"user_id": userId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return 0, err
	}

	err = er.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil

}

func (er *EnrollmentRepository) GetCountOfEnrolledStudent(ctx context.Context, courseId uuid.UUID) (int, error) {
	var count int
	query, args, err := sq.
		Select("Count(*)").
		From("enrollments").
		Where(sq.Eq{"course_id": courseId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return 0, err
	}

	err = er.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (er *EnrollmentRepository) GetActiveCourse(ctx context.Context, userId uuid.UUID) (int, error) {
	var count int
	query, args, err := sq.
		Select("Count(*)").
		From("USER_COURSE_PROGRESS AS UCP").
		Where(sq.Eq{"user_id": userId}).
		Where("	ucp.last_accessed_at >= NOW() - INTERVAL '1 hour'").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return 0, err
	}

	err = er.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil

}

func (er *EnrollmentRepository) GetPaymentTransactionDetail(ctx context.Context, transactionId uuid.UUID) (*domain.CheckoutSession, error) {
	var transaction domain.CheckoutSession
	query, args, err := sq.
		Select(
			"id",
			"user_id",
			"product_type",
			"product_id",
		).
		From("checkout_session").
		Where(sq.Eq{"id": transactionId}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = er.DB.QueryRow(ctx, query, args...).Scan(
		&transaction.Id,
		&transaction.UserId,
		&transaction.ProductType,
		&transaction.ProductId,
	)
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

func (cr *EnrollmentRepository) UpdatePaymentStatus(ctx context.Context, status string, transactionId uuid.UUID) error {
	query, args, err := sq.
		Update("payments").
		Set("status", status).
		Where(sq.Eq{"checkout_session_id": transactionId}).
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

func (cr *EnrollmentRepository) UpdateIsCheckoutSessionCompletedToTrue(ctx context.Context, transactionId uuid.UUID) error {
	query, args, err := sq.
		Update("checkout_session").
		Set("is_completed", true).
		Where(sq.Eq{"id": transactionId}).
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
