package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type CourseService struct {
	repo              port.CourseRepository
	enrollmentService port.EnrollmentService
}

func NewCourseService(repo port.CourseRepository, eservice port.EnrollmentService) *CourseService {
	return &CourseService{repo: repo, enrollmentService: eservice}
}

func (s *CourseService) RegisterCourse(ctx context.Context, c *domain.CourseAggegate) (*domain.CourseAggegate, error) {

	exists, err := s.repo.IsCourseTitleExists(ctx, c.Courses.CourseTitle, c.Courses.CreatedBy)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrConflictingData
	}

	c.Courses.ID = uuid.New()
	now := time.Now()

	c.Courses.CreatedAt = now
	c.Courses.UpdatedAt = now

	id, err := s.repo.GetCategoryIdByCategoryName(ctx, c.CourseCategory.Name)

	if err != nil {
		return nil, domain.ErrDataNotFound
	}

	c.Courses.Category = id

	course, err := s.repo.CreateCourse(ctx, c)
	if err != nil {
		return nil, err
	}

	return course, nil

}

func (s *CourseService) GetCourse(ctx context.Context, c *domain.Courses) ([]domain.CourseListAggregate, error) {

	received_courses, err := s.repo.GetCourse(ctx, c)
	if err != nil {
		return nil, err
	}

	var CoursesAggregate []domain.CourseListAggregate

	for _, course := range received_courses {
		student_count, err := s.enrollmentService.GetCountOfEnrolledStudent(ctx, course.ID)
		if err != nil {
			return nil, err
		}

		courseAggregate := domain.CourseListAggregate{
			Courses: *course,
			Count:   student_count,
		}

		CoursesAggregate = append(CoursesAggregate, courseAggregate)
	}

	return CoursesAggregate, nil

}

func (s *CourseService) UpdateCourse(ctx context.Context, c *domain.Courses, courseCategory string) (*domain.Courses, error) {

	id, err := s.repo.GetCategoryIdByCategoryName(ctx, courseCategory)
	if err != nil {
		return nil, errors.New("error Fetching category Name")
	}

	c.Category = id

	existingCourse, err := s.repo.GetCourseByID(ctx, c.ID)

	if err != nil {
		if errors.Is(err, domain.ErrDataNotFound) {
			return nil, err
		}
		return nil, err
	}

	emptyData := c.CourseDescription == "" &&
		c.Category == uuid.Nil &&
		c.CoverImage == "" &&
		c.CourseTitle == "" &&
		c.CourseLevel == ""

	if emptyData {
		return nil, errors.New("empty Data")
	}

	sameData := c.CourseDescription == existingCourse.CourseDescription &&
		c.CourseTitle == existingCourse.CourseTitle &&
		c.CourseLevel == existingCourse.CourseLevel &&
		c.CoverImage == existingCourse.CoverImage &&
		c.Category == existingCourse.Category

	if sameData {
		return nil, nil
	}

	c.ID = existingCourse.ID

	updatedCourse, err := s.repo.UpdateCourse(ctx, c)

	if err != nil {
		return nil, err
	}
	return updatedCourse, nil

}

func (s *CourseService) GetDetailCourse(ctx context.Context, userID, courseID uuid.UUID) (*domain.CourseDetails, error) {
	return s.repo.GetDetailCourse(ctx, userID, courseID)
}

func (s *CourseService) UpdateCourseStatus(ctx context.Context, status string, courseID uuid.UUID) error {

	if status != "draft" && status != "published" && status != "archived" {
		return errors.New("status not accepted")
	}

	if status == "published" {
		chaptercount, err := s.repo.GetChapterCount(ctx, courseID)
		if err != nil {
			return errors.New("error in getting the count")
		}
		if chaptercount == 0 {
			s.repo.UpdateCourseStatus(ctx, "draft", courseID)
			return errors.New("to publish course you must have atleast one published chapter ")
		}
	}

	return s.repo.UpdateCourseStatus(ctx, status, courseID)

}

func (s *CourseService) UpdateCoursePrice(ctx context.Context, price float64, courseID uuid.UUID) error {
	return s.repo.UpdateCoursePrice(ctx, price, courseID)
}

func (s *CourseService) DeleteCourse(ctx context.Context, courseId uuid.UUID) error {

	course, err := s.repo.GetCourseByID(ctx, courseId)
	if err != nil {

		return domain.ErrDataNotFound
	}

	err = s.repo.DeleteCourseByID(ctx, course.ID)
	if err != nil {
		return err
	}

	return nil

}

func (s *CourseService) GetCategoryName(ctx context.Context) ([]domain.CategoryList, error) {
	return s.repo.GetCategoryName(ctx)
}
func (s *CourseService) GetInstructorNameOfPublishedCourse(ctx context.Context) ([]*domain.InstructorList, error) {
	return s.repo.GetInstructorNameOfPublishedCourse(ctx)

}
func (s *CourseService) GetAllCourse(ctx context.Context, categoryParam, userParam string, page, size uint64, searchstring string) ([]*domain.CourseList, int, error) {
	var categoryIDs []string
	var userIDs []string

	if categoryParam != "" {
		categoryIDs = strings.Split(categoryParam, ",")
	}
	if userParam != "" {
		userIDs = strings.Split(userParam, ",")
	}
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 9
	}

	return s.repo.GetAllCourse(ctx, categoryIDs, userIDs, page, size, searchstring)
}
func (s *CourseService) GetCourseDetailsForStudent(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error) {
	return s.repo.GetCourseDetailsForStudent(ctx, courseID)
}

func (s *CourseService) GetCourseDetailsForEnrolledStudent(ctx context.Context, courseID, userID uuid.UUID) (*domain.CourseDetailsForStudent, error) {
	// check enrollment
	err := s.enrollmentService.IsStudentEnrolled(ctx, userID, courseID)
	if err != nil {
		return nil, err
	}

	return s.repo.GetCourseDetailsForEnrolledStudent(ctx, userID, courseID)
}

func (s *CourseService) GetOneCourse(ctx context.Context, courseID uuid.UUID) (*domain.CourseList, error) {
	return s.repo.GetOneCourse(ctx, courseID)
}
