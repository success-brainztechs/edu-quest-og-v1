package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type ProgressTrackingRepository struct {
	DB *postgres.DB
}

func NewProgressTrackingRepository(db *postgres.DB) *ProgressTrackingRepository {

	return &ProgressTrackingRepository{DB: db}

}
func (pt *ProgressTrackingRepository) InsertIntoUserCourseProgress(ctx context.Context, courseProgress *domain.UserCourseProgress) (*domain.UserCourseProgress, error) {
	query, args, err := sq.
		Insert("user_course_progress").
		Columns("id", "user_id", "course_id", "progress_percentage", "is_completed", "last_accessed_at", "created_at", "updated_at").
		Values(courseProgress.Id, courseProgress.UserId, courseProgress.CourseID, 5, "false", time.Now(), time.Now(), time.Now()).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err

	}

	err = pt.DB.QueryRow(ctx, query, args...).Scan(&courseProgress.Id)
	if err != nil {
		return nil, err
	}
	return courseProgress, nil
}
func (pt *ProgressTrackingRepository) GetUserProgressCourseIdFromCourseIdAndUserId(ctx context.Context, courseID, userId uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Select("id").
		From("user_course_progress").
		Where(sq.Eq{"course_id": courseID}).
		Where(sq.Eq{"user_id": userId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, err
	}
	var userCourseProgressID uuid.UUID

	err = pt.DB.QueryRow(ctx, query, args...).Scan(&userCourseProgressID)
	return userCourseProgressID, err
}

func (pt *ProgressTrackingRepository) UpdateUserProgressCourseTimeStamp(ctx context.Context, userCourseProgressid, lessonID uuid.UUID) error {

	query, args, err := sq.Update("user_course_progress").
		Set("last_accessed_at", sq.Expr("NOW()")).
		Set("last_viewed_lesson_id", lessonID).
		Where(sq.Eq{"id": userCourseProgressid}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query: %w", err)
	}
	_, err = pt.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to build SQL query: %w", err)
	}
	return nil

}

func (pt *ProgressTrackingRepository) InsertIntoUserLessonProgress(ctx context.Context, lessonProgress *domain.UserLessonProgress) (*domain.UserLessonProgress, error) {

	query, args, err := sq.
		Insert("user_lesson_progress").
		Columns("id", "user_id", "lesson_id", "course_id", "is_completed", "completed_at", "created_at", "updated_at").
		Values(lessonProgress.ID, lessonProgress.UserId, lessonProgress.LessonId, lessonProgress.CourseId, "true", time.Now(), time.Now(), time.Now()).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err

	}

	err = pt.DB.QueryRow(ctx, query, args...).Scan(&lessonProgress.ID)
	if err != nil {
		return nil, err
	}
	return lessonProgress, nil
}

func (pt *ProgressTrackingRepository) GetCompletedLessonCountByCourseID(ctx context.Context, userID, courseID uuid.UUID) (int, error) {
	var count int

	query, args, err := sq.
		Select("COUNT(lesson_id)").
		From("user_lesson_progress").
		Where(sq.Eq{"user_id": userID}).
		Where(sq.Eq{"course_id": courseID}).
		Where(sq.Eq{"is_completed": true}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, err
	}

	err = pt.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (pt *ProgressTrackingRepository) UpdateCourseProgressPercent(ctx context.Context, ucp *domain.UserCourseProgress) error {

	query, args, err := sq.Update("user_course_progress").
		Set("progress_percentage", ucp.ProgressPercentage).
		Where(sq.Eq{"course_id": ucp.CourseID}).
		Where(sq.Eq{"user_id": ucp.UserId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query: %w", err)
	}
	_, err = pt.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to build SQL query: %w", err)
	}
	return nil

}
func (pt *ProgressTrackingRepository) UpdateCourseToCompleted(ctx context.Context, ucp *domain.UserCourseProgress) error {

	query, args, err := sq.Update("user_course_progress").
		Set("is_completed", true).
		Set("completed_at", time.Now()).
		Where(sq.Eq{"course_id": ucp.CourseID}).
		Where(sq.Eq{"user_id": ucp.UserId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query: %w", err)
	}
	_, err = pt.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to build SQL query: %w", err)
	}
	return nil

}

func (pr *ProgressTrackingRepository) GetCountOfCompletedLessonsByChapterID(ctx context.Context, userID, chapterID uuid.UUID) (int, error) {
	query, args, err := sq.Select("COUNT(ulp.id) AS completed_count").
		From("user_lesson_progress AS ulp").
		Join("lessons AS l ON l.id = ulp.lesson_id").
		Where(sq.Eq{"ulp.user_id": userID}).
		Where(sq.Eq{"l.chapter_id": chapterID}).
		Where(sq.Eq{"ulp.is_completed": true}).
		Where("l.deleted_at IS NULL").
		GroupBy("l.chapter_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, err
	}

	var completedCount int
	err = pr.DB.QueryRow(ctx, query, args...).Scan(&completedCount)
	if err != nil {
		return 0, err
	}

	return completedCount, nil
}

func (pt *ProgressTrackingRepository) InsertIntoChapterProgress(ctx context.Context, progress *domain.UserChapterProgress) (uuid.UUID, error) {

	query, args, err := sq.
		Insert("user_chapter_progress").
		Columns("id", "user_id", "chapter_id", "course_id", "is_completed", "completed_at").
		Values(progress.ID, progress.UserID, progress.ChapterID, progress.CourseID, progress.Is_Completed, time.Now()).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, err

	}

	var cp uuid.UUID

	err = pt.DB.QueryRow(ctx, query, args...).Scan(&cp)
	if err != nil {
		return uuid.Nil, err
	}
	return cp, nil
}

func (pr *ProgressTrackingRepository) GetCourseIDFromLessonID(ctx context.Context, LessonId uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Select("cousre_id").
		From("user_lesson_progress").
		Where(sq.Eq{"lesson_id": LessonId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, err
	}

	var courseID uuid.UUID
	err = pr.DB.QueryRow(ctx, query, args...).Scan(&courseID)
	if err != nil {
		return uuid.Nil, err
	}

	return courseID, nil
}

func (r *ProgressTrackingRepository) GetCompletedLessonsByCourseAndUser(ctx context.Context, courseID uuid.UUID, userID uuid.UUID) ([]*domain.CompletedLesson, error) {
	query, args, err := sq.
		Select("ULP.LESSON_ID", "L.LESSON_DURATION").
		From("USER_LESSON_PROGRESS ULP").
		Join("LESSONS L ON ULP.LESSON_ID = L.ID").
		Join("COURSES C ON C.ID = ULP.COURSE_ID").
		Where(sq.Eq{
			"ULP.COURSE_ID":    courseID,
			"ULP.USER_ID":      userID,
			"ULP.IS_COMPLETED": true,
		}).
		Where("L.QUIZ_ID IS NULL").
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

	var lessons []*domain.CompletedLesson
	for rows.Next() {
		var lesson domain.CompletedLesson

		if err := rows.Scan(&lesson.LessonID, &lesson.LessonDuration); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		lessons = append(lessons, &lesson)
	}

	return lessons, nil
}

func (r *ProgressTrackingRepository) GetCompletedLessonDurations(ctx context.Context, userID uuid.UUID) ([]*string, error) {
	query, args, err := sq.
		Select("L.LESSON_DURATION").
		From("USER_LESSON_PROGRESS ULP").
		Join("LESSONS L ON  L.ID=ULP.LESSON_ID").
		Where(sq.Eq{
			"ULP.USER_ID": userID,
		}).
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

	var lessondurations []*string
	for rows.Next() {
		var lessonduration string

		if err := rows.Scan(&lessonduration); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		lessondurations = append(lessondurations, &lessonduration)
	}

	return lessondurations, nil

}
func (r *ProgressTrackingRepository) GetCompletedCourseCountByUserId(ctx context.Context, userID uuid.UUID) (int, error) {
	query, args, err := sq.
		Select("COUNT(*)").
		From("USER_COURSE_PROGRESS").
		Where(sq.Eq{
			"USER_ID":      userID,
			"IS_COMPLETED": "true",
		}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, fmt.Errorf("failed to build SQL: %w", err)
	}
	var count int
	err = r.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil

}
