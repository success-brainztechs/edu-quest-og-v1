package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type LessonService struct {
	Repo port.LessonRepository
}

func NewLessonService(repo port.LessonRepository) *LessonService {
	return &LessonService{
		Repo: repo,
	}
}

func (ls *LessonService) Newlesson(ctx context.Context, lss *domain.LessonAggregate) (*domain.LessonAggregate, error) {
	lss.Lesson.ID = uuid.New()
	lss.Lesson.CreatedAt = time.Now()
	lss.Lesson.UpdatedAt = time.Now()

	_, err := ls.Repo.GetChapterIDByURI(ctx, lss.Lesson.ChapterID)

	if err != nil {
		return nil, errors.New("chapterID error")
	}

	lesson, err := ls.Repo.CreateLesson(ctx, lss)
	if err != nil {
		return nil, err
	}

	return lesson, err

}
