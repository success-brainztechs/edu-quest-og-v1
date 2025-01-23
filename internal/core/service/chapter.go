package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type ChapterService struct {
	repo       port.ChaptersRepository
	courserepo port.CourseRepository
}

func NewChapterService(repo port.ChaptersRepository, crepo port.CourseRepository) *ChapterService {
	return &ChapterService{repo: repo,
		courserepo: crepo,
	}
}

func (cs *ChapterService) CreateChapter(ctx context.Context, ch *domain.Chapters) (*domain.Chapters, error) {

	ch.ID = uuid.New()

	now := time.Now()
	ch.CreatedAt = now
	ch.UpdatedAt = now

	_, err := cs.courserepo.GetCourseIDByURI(ctx, ch.CourseID)
	if err != nil {
		return nil, errors.New("courseId error ")
	}

	chapter, err := cs.repo.NewChapter(ctx, ch)
	if err != nil {
		return nil, err
	}

	return chapter, err

}
