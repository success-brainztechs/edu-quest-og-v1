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
	GetCourse(ctx context.Context, course *domain.Courses) ([]*domain.Courses, error)
}
type CourseService interface {
	RegisterCourse(ctx context.Context, course *domain.CourseAggegate) (*domain.CourseAggegate, error)
	GetCourse(ctx context.Context, c *domain.Courses) ([]*domain.Courses, error)
}
