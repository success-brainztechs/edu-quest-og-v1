package repository

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"main.go/internal/adapter/storage/postgres"
	"main.go/internal/core/domain"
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
