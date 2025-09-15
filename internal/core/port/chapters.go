package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type ChaptersRepository interface {
	NewChapter(ctx context.Context, course *domain.Chapters) (*domain.Chapters, error)
	IsChapterTitleExist(ctx context.Context, title string, course_id uuid.UUID) (bool, error)
	GetChapterByID(ctx context.Context, chid uuid.UUID) (*domain.Chapters, error)
	UpdateChapter(ctx context.Context, chapter *domain.Chapters) (*domain.Chapters, error)
	GetChapterOwnerbyID(ctx context.Context, chid uuid.UUID) (uuid.UUID, error)
	DeleteChapterByID(ctx context.Context, chapterID uuid.UUID) error
	UpdateChapterOrder(ctx context.Context, chapterIDs []uuid.UUID) error
}

type ChapterService interface {
	CreateChapter(ctx context.Context, course *domain.Chapters, meta *domain.Meta) (*domain.Chapters, error)
	UpdateChapters(ctx context.Context, chapter *domain.Chapters, meta *domain.Meta) (*domain.Chapters, error)
	DeleteChapter(ctx context.Context, chapter *domain.Chapters, meta *domain.Meta) error
	UpdateChapterOrder(ctx context.Context, chapterIDs []uuid.UUID) error
}
