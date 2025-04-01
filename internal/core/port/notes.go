package port

import (
	"context"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
)

type NotesRepository interface {
	InsertNotes(ctx context.Context, notes *domain.UserLessonNotes) error
	UpdateNotes(ctx context.Context, notes *domain.UserLessonNotes) error
	GetNotesByLessonIDAndUserID(ctx context.Context, userID, lessonID uuid.UUID) (string, error)
}

type NoteService interface {
	InsertNotes(ctx context.Context, notes *domain.UserLessonNotes) error
	UpdateNotes(ctx context.Context, notes *domain.UserLessonNotes) error
	GetNotesByLessonIDAndUserID(ctx context.Context, userID, lessonID uuid.UUID) (string, error)
}
