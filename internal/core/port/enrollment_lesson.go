package port

import (
	"context"

	"main.go/internal/core/domain"
)

type EnrollmentLessonRepository interface {
	InsertInEnrollmentLesson(ctx context.Context, enrollmentDetails *domain.EnrollmentLesson) (*domain.EnrollmentLesson, error)
}
