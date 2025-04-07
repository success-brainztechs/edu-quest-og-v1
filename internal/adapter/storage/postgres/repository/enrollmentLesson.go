package repository

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type EnrollmentLessonRepository struct {
	DB *postgres.DB
}

func NewEnrollmentLessonRepository(db *postgres.DB) *EnrollmentLessonRepository {

	return &EnrollmentLessonRepository{DB: db}

}
func (erl *EnrollmentLessonRepository) InsertInEnrollmentLesson(ctx context.Context, enrollmentDetails *domain.EnrollmentLesson) (*domain.EnrollmentLesson, error) {
	query, args, err := sq.
		Insert("enrollment_lesson").
		Columns("id", "enrollment_id", "course_id", "lesson_id", "user_id", "has_completed", "notes", "is_viewed", "created_at", "updated_at").
		Values(enrollmentDetails.ID, enrollmentDetails.EnrollmentID, enrollmentDetails.CourseID, enrollmentDetails.LessonID, enrollmentDetails.UserID, enrollmentDetails.Has_Completed, enrollmentDetails.IsViewed, time.Now(), time.Now()).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err

	}

	err = erl.DB.QueryRow(ctx, query, args...).Scan(&enrollmentDetails.ID)
	if err != nil {
		return nil, err
	}
	return enrollmentDetails, nil
}
