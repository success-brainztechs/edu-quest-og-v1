package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type EnrollmentLessonRepository interface {
	InsertInEnrollmentLesson(ctx context.Context, enrollmentDetails *domain.EnrollmentLesson) (*domain.EnrollmentLesson, error)
}
