package repository

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"

	"main.go/internal/adapter/storage/postgres"
	"main.go/internal/core/domain"
)

type LessonRepository struct {
	DB *postgres.DB
}

func NewLessonRepository(db *postgres.DB) *LessonRepository {
	return &LessonRepository{
		DB: db,
	}
}

func (lr *LessonRepository) CreateLesson(ctx context.Context, lessons *domain.LessonAggregate) (*domain.LessonAggregate, error) {

	if lessons == nil {
		return nil, fmt.Errorf("lesson aggregate is nil")
	}

	// Validate lesson type and associated data
	switch lessons.Lesson.LessonType {
	case "video":
		if lessons.Video == nil {
			return nil, fmt.Errorf("video data is missing for video lesson")
		}
	case "pdf":
		if lessons.Pdf == nil {
			return nil, fmt.Errorf("pdf data is missing for pdf lesson")
		}
	case "quiz":
		if lessons.Quiz == nil {
			return nil, fmt.Errorf("quiz data is missing for quiz lesson")
		}
	default:
		return nil, fmt.Errorf("invalid lesson type: %s", lessons.Lesson.LessonType)
	}

	tx, err := lr.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	columns := []string{
		"id", "chapter_id", "lesson_type", "created_at", "updated_at",
	}
	values := []any{
		lessons.Lesson.ID,
		lessons.Lesson.ChapterID,
		lessons.Lesson.LessonType,
		lessons.Lesson.CreatedAt,
		lessons.Lesson.UpdatedAt,
	}

	query, args, err := sq.
		Insert("lessons").
		Columns(columns...).
		Values(values...).
		Suffix("Returning id, chapter_id, lesson_type, created_at, updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = lr.DB.QueryRow(ctx, query, args...).Scan(
		&lessons.Lesson.ID,
		&lessons.Lesson.ChapterID,
		&lessons.Lesson.LessonType,
		&lessons.Lesson.CreatedAt,
		&lessons.Lesson.UpdatedAt,
	)
	if err != nil {
		fmt.Println("Error Save Lesson:", err)
		return nil, err
	}
	switch lessons.Lesson.LessonType {
	case "video":
		if lessons.Video != nil {
			videoQuery, videoArgs, err := sq.
				Insert("videos").
				Columns("id", "video_url", "created_at", "updated_at", "title", "lesson_id").
				Values(
					lessons.Video.Id,
					lessons.Video.VideoUrl,
					lessons.Lesson.CreatedAt,
					lessons.Lesson.UpdatedAt,
					lessons.Video.Title,
					lessons.Lesson.ID,
				).
				PlaceholderFormat(sq.Dollar).
				ToSql()
			if err != nil {
				return nil, err
			}

			if _, err := tx.Exec(ctx, videoQuery, videoArgs...); err != nil {
				fmt.Println("Error saving video", err)
				return nil, err
			}

			uquery, uArgs, err := sq.Update("Lessons").
				Set("video_id", lessons.Video.Id).
				Where(sq.Eq{"id": lessons.Lesson.ID}).
				PlaceholderFormat(sq.Dollar).
				ToSql()
			if err != nil {
				return nil, err
			}

			if _, err := tx.Exec(ctx, uquery, uArgs...); err != nil {
				return nil, err
			}
		}
	case "pdf":
		if lessons.Pdf != nil {
			pdfQuery, pdfArgs, err := sq.
				Insert("pdf").
				Columns("id", "pdf_url", "created_at", "updated_at", "title", "lesson_id").
				Values(
					lessons.Pdf.Id,
					lessons.Pdf.PdfUrl,
					lessons.Lesson.CreatedAt,
					lessons.Lesson.UpdatedAt,
					lessons.Pdf.Title,
					lessons.Lesson.ID,
				).
				PlaceholderFormat(sq.Dollar).
				ToSql()
			if err != nil {
				return nil, err
			}

			if _, err := tx.Exec(ctx, pdfQuery, pdfArgs...); err != nil {
				return nil, err
			}

			uquery, uArgs, err := sq.Update("Lessons").
				Set("pdf_id", lessons.Pdf.Id).
				Where(sq.Eq{"id": lessons.Lesson.ID}).
				PlaceholderFormat(sq.Dollar).
				ToSql()
			if err != nil {
				return nil, err
			}

			if _, err := tx.Exec(ctx, uquery, uArgs...); err != nil {
				return nil, err
			}
		}
	case "quiz":
		if lessons.Quiz != nil {
			quizQuery, quizArgs, err := sq.
				Insert("quiz").
				Columns("id", "quiz_url", "created_at", "updated_at", "title", "lesson_id").
				Values(
					lessons.Quiz.Id,
					lessons.Quiz.Quiz_url,
					lessons.Lesson.CreatedAt,
					lessons.Lesson.UpdatedAt,
					lessons.Quiz.Title,
					lessons.Lesson.ID,
				).
				PlaceholderFormat(sq.Dollar).
				ToSql()
			if err != nil {
				return nil, err
			}

			if _, err := tx.Exec(ctx, quizQuery, quizArgs...); err != nil {
				return nil, err
			}

			uquery, uArgs, err := sq.Update("Lessons").
				Set("quiz_id", lessons.Quiz.Id).
				Where(sq.Eq{"id": lessons.Lesson.ID}).
				PlaceholderFormat(sq.Dollar).
				ToSql()
			if err != nil {
				return nil, err
			}

			if _, err := tx.Exec(ctx, uquery, uArgs...); err != nil {
				return nil, err
			}
		}
	default:
		fmt.Println("Unsupported lesson type:", lessons.Lesson.LessonType)
	}

	return lessons, nil
}

func (cr *LessonRepository) GetChapterIDByURI(ctx context.Context, chid uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Select("id").
		From("chapters").
		Where(sq.Eq{"id": chid}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return uuid.Nil, err
	}

	var chapter_id uuid.UUID
	err = cr.DB.QueryRow(ctx, query, args...).Scan(&chapter_id)
	return chapter_id, err
}
