package service

import (
	"context"

	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type NotesService struct {
	Repo port.NotesRepository
}

func NewNoteService(repo port.NotesRepository) *NotesService {
	return &NotesService{Repo: repo}
}

func (ns *NotesService) InsertNotes(ctx context.Context, notes *domain.UserLessonNotes) error {
	return ns.Repo.InsertNotes(ctx, notes)

}

func (ns *NotesService) UpdateNotes(ctx context.Context, notes *domain.UserLessonNotes) error {
	return ns.Repo.UpdateNotes(ctx, notes)

}
