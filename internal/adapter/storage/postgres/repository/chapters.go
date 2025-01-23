package repository

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"main.go/internal/adapter/storage/postgres"
	"main.go/internal/core/domain"
)

type ChaptersRepository struct {
	DB *postgres.DB
}

func NewChapterRepository(db *postgres.DB) *ChaptersRepository {
	return &ChaptersRepository{DB: db}
}
func (cr *ChaptersRepository) NewChapter(ctx context.Context, chapter *domain.Chapters) (*domain.Chapters, error) {

	query, args, err := sq.
		Insert("chapters").
		Columns("id", "course_id", "title", "description", "chapter_order", "created_at", "updated_at").
		Values(chapter.ID, chapter.CourseID, chapter.Title, chapter.Descrption, chapter.Order, chapter.CreatedAt, chapter.UpdatedAt).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&chapter.ID,
	)
	if err != nil {
		return nil, err
	}
	return chapter, nil
}
