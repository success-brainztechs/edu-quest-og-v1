package repository

import (
	"context"
	"database/sql"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type NotesRepository struct {
	DB *postgres.DB
}

func NewNotesRepository(db *postgres.DB) *NotesRepository {
	return &NotesRepository{DB: db}
}

func (nr *NotesRepository) InsertNotes(ctx context.Context, notes *domain.UserLessonNotes) error {
	query, args, err := sq.
		Insert("user_lesson_notes").
		Columns("user_id", "lesson_id", "notes").
		Values(notes.UserID, notes.LessonID, notes.Notes).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}
	_, err = nr.DB.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	return nil
}
func (nr *NotesRepository) UpdateNotes(ctx context.Context, notes *domain.UserLessonNotes) error {
	query, args, err := sq.
		Update("user_lesson_notes").
		Set("notes", notes.Notes).
		Where(sq.Eq{"user_id": notes.UserID}).
		Where(sq.Eq{"lesson_id": notes.LessonID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return err
	}
	_, err = nr.DB.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	return nil

}

func (nr *NotesRepository) GetNotesByLessonIDAndUserID(ctx context.Context, UserID, LessonID uuid.UUID) (string, error) {

	query, args, err := sq.
		Select("notes").
		From("user_lesson_notes").
		Where(sq.Eq{"user_id": UserID}).
		Where(sq.Eq{"lesson_id": LessonID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return "", err
	}
	var receivedNote sql.NullString

	err = nr.DB.QueryRow(ctx, query, args...).Scan(&receivedNote)

	if err != nil {
		if err == pgx.ErrNoRows {

			return "", domain.ErrDataNotFound
		}

		return "", err
	}
	return receivedNote.String, nil

}
