package port

import (
	"context"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
)

//go:generate mockgen -source=course.go -destination=mock/course.go -package=mock
type CourseRepository interface {
	GetCourseIDByURI(ctx context.Context, courseId uuid.UUID) (uuid.UUID, error)

	GetCategoryIdByCategoryName(ctx context.Context, coursecategory string) (uuid.UUID, error)

	CreateCourse(ctx context.Context, course *domain.CourseAggegate) (*domain.CourseAggegate, error)
	IsCourseTitleExists(ctx context.Context, title string, createdBy uuid.UUID) (bool, error)
	GetCourse(ctx context.Context, course *domain.Courses) ([]*domain.Courses, error)
	UpdateCourse(ctx context.Context, course *domain.Courses) (*domain.Courses, error)
	GetCourseByID(ctx context.Context, courseID uuid.UUID) (*domain.Courses, error)
	GetDetailCourse(ctx context.Context, courseID, userID uuid.UUID) (*domain.CourseDetails, error)
	UpdateCourseStatus(ctx context.Context, status string, courseID uuid.UUID) error
	DeleteCourseByID(ctx context.Context, courseID uuid.UUID) error
	GetCategoryName(ctx context.Context) ([]domain.CategoryList, error)

	GetInstructorNameOfPublishedCourse(ctx context.Context) ([]*domain.InstructorList, error)
	GetAllCourse(ctx context.Context, categoryIDs []string, usersIDs []string, page, size uint64) ([]*domain.CourseList, int, error)
	GetCourseDetailsForStudent(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error)
	//GetCourseDetailsForStudent(ctx context.Context, courseID uuid.UUID, userId uuid.UUID) (*domain.CourseDetailsForStudent, error)
	GetCourseDetailsForEnrolledStudent(ctx context.Context, userId, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error)
	//GetCourseDetailsForEnrolledStudent(ctx context.Context, courseID, userId uuid.UUID) (*domain.CourseDetailsForStudent, error)
	//GetCourseDetailsForEnrolledStudent(ctx context.Context, courseID uuid.UUID, userID uuid.UUID) (*domain.CourseDetailsForStudent, error)
	//GetCourseDetailsForEnrolledStudent(ctx context.Context, courseID, userId uuid.UUID) (*domain.CourseDetailsForStudent, error)
	//GetCourseDetailsForEnrolledStudent(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error)
	GetChapterCount(ctx context.Context, course_id uuid.UUID) (int, error)
	GetOneCourse(ctx context.Context, courseID uuid.UUID) (*domain.CourseList, error)
}
type CourseService interface {
	RegisterCourse(ctx context.Context, course *domain.CourseAggegate) (*domain.CourseAggegate, error)
	GetCourse(ctx context.Context, c *domain.Courses) ([]*domain.Courses, error)
	GetDetailCourse(ctx context.Context, userID, courseID uuid.UUID) (*domain.CourseDetails, error)
	UpdateCourseStatus(ctx context.Context, status string, courseID uuid.UUID) error
	UpdateCourse(ctx context.Context, c *domain.Courses, courseCategory string) (*domain.Courses, error)
	DeleteCourse(ctx context.Context, courseId uuid.UUID) error
	GetCategoryName(ctx context.Context) ([]domain.CategoryList, error)
	GetAllCourse(ctx context.Context, categoryIDs string, usersIDs string, page, size uint64) ([]*domain.CourseList, int, error)
	//GetAllCourse(ctx context.Context, categoryIDs string, usersIDs string) ([]*domain.CourseList, error)
	GetInstructorNameOfPublishedCourse(ctx context.Context) ([]*domain.InstructorList, error)
	GetCourseDetailsForStudent(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error)
	//GetCourseDetailsForStudent(ctx context.Context, courseID uuid.UUID, userId uuid.UUID) (*domain.CourseDetailsForStudent, error)
	//GetCourseDetailsForEnrolledStudent(ctx context.Context, courseID uuid.UUID, userID uuid.UUID) (*domain.CourseDetailsForStudent, error)
	//GetCourseDetailsForEnrolledStudent(ctx context.Context, courseID uuid.UUID,userID) (*domain.CourseDetailsForStudent, error)
	GetOneCourse(ctx context.Context, courseID uuid.UUID) (*domain.CourseList, error)
	GetCourseDetailsForEnrolledStudent(ctx context.Context, courseID, userID uuid.UUID) (*domain.CourseDetailsForStudent, error)
}
