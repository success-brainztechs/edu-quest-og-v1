package port

import (
	"context"

	"main.go/internal/core/domain"
)

type ChaptersRepository interface {
	NewChapter(ctx context.Context, course *domain.Chapters) (*domain.Chapters, error)
}

type ChapterService interface {
	CreateChapter(ctx context.Context, course *domain.Chapters) (*domain.Chapters, error)
}
