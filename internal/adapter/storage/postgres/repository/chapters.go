package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/lib/pq"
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

func (chr *ChaptersRepository) IsChapterTitleExist(ctx context.Context, title string, course_id uuid.UUID) (bool, error) {
	query, args, err := sq.
		Select("1").
		From("chapters").
		Where(sq.And{
			sq.Eq{"title": title},
			sq.Eq{"course_id": course_id},
			sq.Expr("deleted_at IS NULL"),
		}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return false, err
	}

	var exists int
	err = chr.DB.QueryRow(ctx, query, args...).Scan(&exists)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}
func (cr *ChaptersRepository) GetChapterOwnerbyID(ctx context.Context, chid uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Select("C.CREATED_BY").
		From("CHAPTERS CH").
		Join("COURSES C ON C.ID = CH.COURSE_ID").
		Where(sq.Eq{"CH.ID": chid}).
		Where("C.DELETED_AT IS NULL").
		Where("CH.DELETED_AT IS NULL").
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
	var deleted_at sql.NullTime
	query, args, err := sq.
		Select("id", "course_id", "title", "description", "updated_at", "status", "deleted_at").
		From("chapters").
		Where(sq.Eq{"id": chid}).
		Where("deleted_at IS NULL").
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
		&deleted_at,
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

func (chr *ChaptersRepository) DeleteChapterByID(ctx context.Context, chapter_id uuid.UUID) error {

	tx, err := chr.DB.Begin(ctx)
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
		Update("chapters").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": chapter_id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return err
	}

	_, err = chr.DB.Exec(ctx, query, args...)
	if err != nil {

		return err
	}

	lquery, args, err := sq.
		Update("lessons").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"chapter_id": chapter_id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {

		return err
	}

	_, err = chr.DB.Exec(ctx, lquery, args...)

	if err != nil {

		return err
	}

	vquery, args, err := sq.
		Update("videos").
		Set("deleted_at", time.Now()).
		Where("id IN (SELECT video_id FROM lessons WHERE chapter_id = ?)", chapter_id).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {

		return err
	}

	_, err = chr.DB.Exec(ctx, vquery, args...)

	if err != nil {

		return err
	}

	pquery, args, err := sq.
		Update("pdf").
		Set("deleted_at", time.Now()).
		Where("id IN (SELECT pdf_id FROM lessons WHERE chapter_id = ?)", chapter_id).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {

		return err
	}

	_, err = chr.DB.Exec(ctx, pquery, args...)

	if err != nil {

		return err
	}

	qquery, args, err := sq.
		Update("quiz").
		Set("deleted_at", time.Now()).
		Where("id IN (SELECT quiz_id FROM lessons WHERE chapter_id = ?)", chapter_id).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}
	_, err = chr.DB.Exec(ctx, qquery, args...)

	if err != nil {
		return err
	}

	rquery, args, err := sq.
		Update("question").
		Set("deleted_at", time.Now()).
		Where("quiz_id IN (SELECT quiz_id FROM lessons WHERE chapter_id = ?)", chapter_id).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = chr.DB.Exec(ctx, rquery, args...)

	if err != nil {
		return err
	}

	squery, args, err := sq.
		Update("answer").
		Set("deleted_at", time.Now()).
		Where("question_id IN (SELECT id FROM question WHERE quiz_id IN (SELECT quiz_id FROM lessons WHERE chapter_id = ?))", chapter_id).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = chr.DB.Exec(ctx, squery, args...)

	if err != nil {
		return err
	}

	return nil

}

func (chr *ChaptersRepository) UpdateChapterOrder(ctx context.Context, chapterIDs []uuid.UUID) error {
	query := `
WITH input_data(id, ord) AS (
		SELECT * FROM unnest($1::uuid[]) WITH ORDINALITY
	)
  UPDATE chapters SET 
    chapter_order = input_data.ord
  FROM input_data 
  WHERE chapters.id = input_data.id;

`

	_, err := chr.DB.Exec(ctx, query, pq.Array(chapterIDs))
	if err != nil {
		return fmt.Errorf("failed to update chapter order: %w", err)
	}
	return nil
}
