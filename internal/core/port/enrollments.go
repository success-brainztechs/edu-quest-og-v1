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
	GetCourseListOfEnrolledCourses(ctx context.Context, userID uuid.UUID, page, size uint64) ([]*domain.CourseList, int, error)
	GetCourseCountOfEnrolledStudent(ctx context.Context, userId uuid.UUID) (int, error)
	GetEnrollmentIdByCourseIdAndUserID(ctx context.Context, CourseId uuid.UUID, userID uuid.UUID) (uuid.UUID, error)
}

type EnrollmentService interface {
	Enroll(ctx context.Context, enrolledstudent *domain.Enrollments) (*domain.Enrollments, error)
	IsStudentEnrolled(ctx context.Context, userID, courseId uuid.UUID) error
	GetAllCourseListforEnrolledStudent(ctx context.Context, userID uuid.UUID, page, size uint64) ([]*domain.CourseList, int, error)
	GetCourseCountOfEnrolledStudent(ctx context.Context, userId uuid.UUID) (int, error)
}
