package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

//go:generate mockgen -source=course.go -destination=mock/course.go -package=mock
type EnrollmentRepository interface {
	InsertEnrolledStudent(ctx context.Context, enrolledstudent *domain.Enrollments, courseProgress *domain.UserCourseProgress) (*domain.Enrollments, *domain.UserCourseProgress, error)
	GetEnrolledStudentIDByCourseId(ctx context.Context, CourseId uuid.UUID, userID uuid.UUID) (bool, error)
	//GetCourseCountOfEnrolledStudent(ctx context.Context, userId uuid.UUID) (int, error)
	GetEnrollmentIdByCourseIdAndUserID(ctx context.Context, CourseId uuid.UUID, userID uuid.UUID) (uuid.UUID, error)
	GetCountOfCompeltedCourse(ctx context.Context, userId uuid.UUID) (int, error)
	GetActiveCourse(ctx context.Context, userId uuid.UUID) (int, error)
	GetCountOfEnrolledCourse(ctx context.Context, userId uuid.UUID) (int, error)
	GetCountOfEnrolledStudent(ctx context.Context, courseId uuid.UUID) (int, error)
	GetCourseListOfEnrolledCourses(ctx context.Context, userID uuid.UUID, page, size uint64, filter string) ([]*domain.CourseListForEnrolledStudent, int, error)
	GetPaymentTransactionDetail(ctx context.Context, transactionId uuid.UUID) (*domain.CheckoutSession, error)
	UpdatePaymentStatus(ctx context.Context, status string, transactionId uuid.UUID) error
	UpdateIsCheckoutSessionCompletedToTrue(ctx context.Context, transactionId uuid.UUID) error
}

type EnrollmentService interface {
	Enroll(ctx context.Context, e *domain.Enrollments) (*domain.Enrollments, *domain.UserCourseProgress, error)
	//Enroll(ctx context.Context, enrolledstudent *domain.Enrollments) (*domain.Enrollments, error)
	IsStudentEnrolled(ctx context.Context, userID, courseID uuid.UUID) error
	GetCountOfEnrolledStudent(ctx context.Context, courseId uuid.UUID) (int, error)
	//GetCourseCountOfEnrolledStudent(ctx context.Context, userId uuid.UUID) (int, error)
	GetAllCourseListforEnrolledStudent(ctx context.Context, userID uuid.UUID, page, size uint64, filter string) ([]*domain.CourseListForEnrolledStudent, int, error)
	GetCountOfEnrolledActiveCompletedCourse(ctx context.Context, userId uuid.UUID) (*domain.CourseCount, error)
}
