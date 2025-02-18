package port

import (
	"context"

	"main.go/internal/core/domain"
)

//go:generate mockgen -source=course.go -destination=mock/course.go -package=mock
type EnrollmentRepository interface {
	InsertEnrolledStudent(ctx context.Context, enrolledstudent *domain.Enrollments) (*domain.Enrollments, error)
}

type EnrollmentService interface {
	Enroll(ctx context.Context, enrolledstudent *domain.Enrollments) (*domain.Enrollments, error)
}
