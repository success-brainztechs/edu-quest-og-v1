package port

import (
	"context"

	"main.go/internal/core/domain"
)

type ProgressTrackingRepository interface {
	InsertIntoUserLessonProgress(ctx context.Context, lessonProgress *domain.User_Lesson_Progress) (*domain.User_Lesson_Progress, error)
}

type ProgressTrackingService interface {
	InsertForLessonProgress(ctx context.Context, lessProgress *domain.User_Lesson_Progress) (*domain.User_Lesson_Progress, error)
}
