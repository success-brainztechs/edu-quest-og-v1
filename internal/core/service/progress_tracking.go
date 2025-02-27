package service

import (
	"context"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type ProgressTrackingService struct {
	repo port.ProgressTrackingRepository
}

func NewProgressTrackingService(Repo port.ProgressTrackingRepository) *ProgressTrackingService {
	return &ProgressTrackingService{repo: Repo}
}

func (lp *ProgressTrackingService) InsertForLessonProgress(ctx context.Context, lessProgress *domain.User_Lesson_Progress) (*domain.User_Lesson_Progress, error) {

	lessProgress.ID = uuid.New()

	lsstrack, err := lp.repo.InsertIntoUserLessonProgress(ctx, lessProgress)
	if err != nil {
		return nil, err
	}

	return lsstrack, nil

}
