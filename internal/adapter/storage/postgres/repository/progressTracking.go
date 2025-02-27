package repository

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"
	"main.go/internal/adapter/storage/postgres"
	"main.go/internal/core/domain"
)

type ProgressTrackingRepository struct {
	DB *postgres.DB
}

func NewProgressTrackingRepository(db *postgres.DB) *ProgressTrackingRepository {

	return &ProgressTrackingRepository{DB: db}

}

func (pt *ProgressTrackingRepository) InsertIntoUserLessonProgress(ctx context.Context, lessonProgress *domain.User_Lesson_Progress) (*domain.User_Lesson_Progress, error) {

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
