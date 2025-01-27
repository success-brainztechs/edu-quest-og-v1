package repository

import (
	"context"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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
		Values(chapter.ID, chapter.CourseID, chapter.Title, chapter.Description, chapter.Order, chapter.CreatedAt, chapter.UpdatedAt).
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
func (cr *ChaptersRepository) GetChapterOwnerbyID(ctx context.Context, chid uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Select("users.ID").
		From("chapters").Join("courses ON courses.id=chapters.course_id").
		Join("users ON users.id=courses.created_by").
		Where(sq.Eq{"chapters.id": chid}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err = cr.DB.QueryRow(ctx, query, args...).Scan(&id)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil

}

func (cr *ChaptersRepository) GetChapterByID(ctx context.Context, chid uuid.UUID) (*domain.Chapters, error) {
	query, args, err := sq.
		Select("id", "course_id", "title", "description", "updated_at", "status").
		From("chapters").
		Where(sq.Eq{"id": chid}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	var chapter domain.Chapters

	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&chapter.ID,
		&chapter.CourseID,
		&chapter.Title,
		&chapter.Description,
		&chapter.UpdatedAt,
		&chapter.Status,
	)

	if err != nil {
		return nil, err
	}

	return &chapter, nil
}

func (cr *ChaptersRepository) UpdateChapter(ctx context.Context, chapter *domain.Chapters) (*domain.Chapters, error) {

	title := nullString(chapter.Title)
	description := nullString(chapter.Description)

	query, args, err := cr.DB.QueryBuilder.Update("chapters").
		Set("title", sq.Expr("COALESCE(?, title)", title)).
		Set("description", sq.Expr("COALESCE(?, description)", description)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": chapter.ID}).
		Suffix("RETURNING id,course_id,title, description, updated_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	// Execute the query
	row := cr.DB.QueryRow(ctx, query, args...)
	if err := row.Scan(
		&chapter.ID,
		&chapter.CourseID,
		&chapter.Title,
		&chapter.Description,
		&chapter.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("chapter not found; update failed")
		}

		if cr.DB.ErrorCode(err) == "23505" {
			return nil, errors.New("conflict with existing unique data")
		}

		return nil, fmt.Errorf("database execution error: %w", err)
	}

	return chapter, nil
}
