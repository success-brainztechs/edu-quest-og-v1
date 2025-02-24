package port

import (
	"context"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
)

//go:generate mockgen -source=course.go -destination=mock/course.go -package=mock
type EnrollmentRepository interface {
	InsertEnrolledStudent(ctx context.Context, enrolledstudent *domain.Enrollments) (*domain.Enrollments, error)
	GetEnrolledStudentIDByCourseId(ctx context.Context, CourseId uuid.UUID, userID uuid.UUID) (bool, error)
}

type EnrollmentService interface {
	Enroll(ctx context.Context, enrolledstudent *domain.Enrollments) (*domain.Enrollments, error)
	IsStudentEnrolled(ctx context.Context, userID, courseId uuid.UUID) error
}
