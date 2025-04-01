package port

import (
	"context"

	"main.go/internal/core/domain"
)

type NotesRepository interface {
	InsertNotes(ctx context.Context, notes *domain.UserLessonNotes) error
	UpdateNotes(ctx context.Context, notes *domain.UserLessonNotes) error
}

type NoteService interface {
	InsertNotes(ctx context.Context, notes *domain.UserLessonNotes) error
	UpdateNotes(ctx context.Context, notes *domain.UserLessonNotes) error
}
