package port

import (
	"context"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
)

type LessonRepository interface {
	CreateLesson(ctx context.Context, lessons *domain.LessonAggregate) (*domain.LessonAggregate, error)
	GetChapterIDByURI(ctx context.Context, chid uuid.UUID) (uuid.UUID, error)
}

type LessonService interface {
	Newlesson(ctx context.Context, lss *domain.LessonAggregate) (*domain.LessonAggregate, error)
}
