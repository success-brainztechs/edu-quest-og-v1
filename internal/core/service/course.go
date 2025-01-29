package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type CourseService struct {
	repo port.CourseRepository
}

func NewCourseService(repo port.CourseRepository) *CourseService {
	return &CourseService{repo: repo}
}

func (s *CourseService) RegisterCourse(ctx context.Context, c *domain.CourseAggegate) (*domain.CourseAggegate, error) {
	// Generate IDs and timestamps

	c.Courses.ID = uuid.New()
	now := time.Now()

	c.Courses.CreatedAt = now
	c.Courses.UpdatedAt = now

	id, err := s.repo.GetCategoryIdByCategoryName(ctx, c.CourseCategory.Name)

	if err != nil {
		return nil, errors.New("error Fetching category Name")
	}

	c.Courses.Category = id

	course, err := s.repo.CreateCourse(ctx, c)
	if err != nil {
		return nil, err
	}

	return course, err

}

func (s *CourseService) GetCourse(ctx context.Context, c *domain.Courses) ([]*domain.Courses, error) {

	received_course, err := s.repo.GetCourse(ctx, c)
	if err != nil {
		return nil, err
	}

	return received_course, err

}
