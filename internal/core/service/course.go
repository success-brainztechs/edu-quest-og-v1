package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type CourseService struct {
	repo              port.CourseRepository
	enrollmentService port.EnrollmentService
	AwsService        port.AwsService
	RatingService     port.RatingsRepository
}

func NewCourseService(repo port.CourseRepository, eservice port.EnrollmentService, Awssvc port.AwsService, ratingService port.RatingsRepository) *CourseService {
	return &CourseService{
		repo:              repo,
		enrollmentService: eservice,
		AwsService:        Awssvc,
		RatingService:     ratingService,
	}
}

func (s *CourseService) RegisterCourse(ctx context.Context, c *domain.CourseAggegate) (*domain.CourseAggegate, error) {

	exists, err := s.repo.IsCourseTitleExists(ctx, c.Courses.CourseTitle, c.Courses.CreatedBy)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrCourseExists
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

	emptyData := c.Category == uuid.Nil &&
		c.CoverImage == "" &&
		c.CourseTitle == "" &&
		c.CourseLevel == ""

	if emptyData {
		return nil, errors.New("empty Data")
	}

	sameData := c.CourseTitle == existingCourse.CourseTitle &&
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
	receivedCourse, err := s.repo.GetDetailCourse(ctx, userID, courseID)
	if err != nil {
		return nil, err
	}

	if receivedCourse.CoverImage != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(receivedCourse.CoverImage)
		if err != nil {
			return nil, err
		}
		receivedCourse.CoverImage = presignedURL
	}
	for chapterIdx, chapter := range receivedCourse.Chapters {
		for lessonIdx, lesson := range chapter.Lessons {
			if lesson.Pdf != nil && lesson.Pdf.PdfUrl != "" {
				pdfPresignedURL, err := s.AwsService.GetPreSignedURLRead(lesson.Pdf.PdfUrl)
				if err != nil {
					return nil, err
				}
				receivedCourse.Chapters[chapterIdx].Lessons[lessonIdx].Pdf.PdfUrl = pdfPresignedURL
			}
		}
	}

	return receivedCourse, nil
}

func (s *CourseService) UpdateCourseStatusByInstructor(ctx context.Context, status string, courseID uuid.UUID) error {

	if status != "draft" && status != "pending_review" {
		return errors.New("status not accepted")
	}
	if status == "pending_review" {
		chaptercount, err := s.repo.GetChapterCount(ctx, courseID)
		if err != nil {
			return errors.New("error in getting the count")
		}
		if chaptercount == 0 {
			s.repo.UpdateCourseStatus(ctx, "draft", courseID)
			return errors.New("to review a course you must have atleast one published chapter ")
		}
	}

	return s.repo.UpdateCourseStatus(ctx, status, courseID)

}
func (s *CourseService) UpdateCourseStatusByAdmin(ctx context.Context, c domain.CourseStatus) error {

	if c.Status != "published" && c.Status != "rejected" {
		return errors.New("status not accepted")
	}

	if c.Status == "published" {
		chaptercount, err := s.repo.GetChapterCount(ctx, c.CourseID)
		if err != nil {
			return errors.New("error in getting the count")
		}
		if chaptercount == 0 {
			s.repo.UpdateCourseStatus(ctx, "draft", c.CourseID)
			return errors.New("to publish course you must have atleast one published chapter ")
		}
	}

	return s.repo.UpdateCourseStatusByAdmin(ctx, c)

}

func (s *CourseService) UpdateCoursePrice(ctx context.Context, price *domain.Price) error {
	return s.repo.UpdateCoursePrice(ctx, price)
}
func (s *CourseService) UpdateCourseDuration(ctx context.Context, duration string, courseID uuid.UUID) error {
	return s.repo.UpdateCourseDuration(ctx, duration, courseID)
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

	receivedCourses, count, err := s.repo.GetAllCourse(ctx, categoryIDs, userIDs, page, size, searchstring)
	if err != nil {
		return nil, 0, err
	}

	for _, course := range receivedCourses {
		if course.CoverImage != "" {
			presignedURL, err := s.AwsService.GetPreSignedURLRead(course.CoverImage)
			if err != nil {
				return nil, 0, err
			}
			course.CoverImage = presignedURL
		}

	}

	return receivedCourses, count, nil

}
func (s *CourseService) GetCourseDetailsForStudent(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error) {

	receivedCourse, err := s.repo.GetCourseDetailsForStudent(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if receivedCourse.Profile.ProfilePic != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(receivedCourse.Profile.ProfilePic)
		if err != nil {
			return nil, err
		}
		receivedCourse.Profile.ProfilePic = presignedURL
	}

	if receivedCourse.CoverImage != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(receivedCourse.CoverImage)
		if err != nil {
			return nil, err
		}
		receivedCourse.CoverImage = presignedURL
	}
	for chapterIdx, chapter := range receivedCourse.Chapters {
		for lessonIdx, lesson := range chapter.Lessons {
			if lesson.Pdf != nil && lesson.Pdf.PdfUrl != "" {
				pdfPresignedURL, err := s.AwsService.GetPreSignedURLRead(lesson.Pdf.PdfUrl)
				if err != nil {
					return nil, err
				}
				receivedCourse.Chapters[chapterIdx].Lessons[lessonIdx].Pdf.PdfUrl = pdfPresignedURL
			}
		}
	}
	return receivedCourse, err

}
func (s *CourseService) GetCourseDetailsForAdmin(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForAdmin, error) {

	receivedCourse, err := s.repo.GetCourseDetailsForAdmin(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if receivedCourse.CoverImage != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(receivedCourse.CoverImage)
		if err != nil {
			return nil, err
		}
		receivedCourse.CoverImage = presignedURL
	}
	for chapterIdx, chapter := range receivedCourse.Chapters {
		for lessonIdx, lesson := range chapter.Lessons {
			if lesson.Pdf != nil && lesson.Pdf.PdfUrl != "" {
				pdfPresignedURL, err := s.AwsService.GetPreSignedURLRead(lesson.Pdf.PdfUrl)
				if err != nil {
					return nil, err
				}
				receivedCourse.Chapters[chapterIdx].Lessons[lessonIdx].Pdf.PdfUrl = pdfPresignedURL
			}
		}
	}
	return receivedCourse, err
}

func (s *CourseService) GetCourseDetailsForEnrolledStudent(ctx context.Context, courseID, userID uuid.UUID) (*domain.CourseDetailsForStudent, error) {

	err := s.enrollmentService.IsStudentEnrolled(ctx, userID, courseID)
	if err != nil {
		return nil, err
	}

	receivedCourse, err := s.repo.GetCourseDetailsForEnrolledStudent(ctx, userID, courseID)
	if err != nil {
		return nil, err
	}
	if receivedCourse.CoverImage != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(receivedCourse.CoverImage)
		if err != nil {
			return nil, err
		}
		receivedCourse.CoverImage = presignedURL
	}
	for chapterIdx, chapter := range receivedCourse.Chapters {
		for lessonIdx, lesson := range chapter.Lessons {
			if lesson.Pdf != nil && lesson.Pdf.PdfUrl != "" {
				pdfPresignedURL, err := s.AwsService.GetPreSignedURLRead(lesson.Pdf.PdfUrl)
				if err != nil {
					return nil, err
				}
				receivedCourse.Chapters[chapterIdx].Lessons[lessonIdx].Pdf.PdfUrl = pdfPresignedURL
			}
		}
	}
	return receivedCourse, err
}

func (s *CourseService) GetOneCourse(ctx context.Context, courseID uuid.UUID) (*domain.CourseList, error) {

	receivedCourse, err := s.repo.GetOneCourse(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if receivedCourse.CoverImage != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(receivedCourse.CoverImage)
		if err != nil {
			return nil, err
		}
		receivedCourse.CoverImage = presignedURL
	}
	return receivedCourse, err
}

func (s *CourseService) GetInstructorDetailByCourseID(ctx context.Context, courseID uuid.UUID) (*domain.Profile, error) {
	return s.repo.GetInstructorDetailByCourseID(ctx, courseID)
}
func (s *CourseService) GetCourseByID(ctx context.Context, courseID uuid.UUID) (*domain.Courses, error) {
	return s.repo.GetCourseByID(ctx, courseID)
}

func (s *CourseService) GetCourseWithInstructorByID(ctx context.Context, courseID uuid.UUID) (*domain.CourseWithInstructor, error) {
	return s.repo.GetCourseWithInstructorByID(ctx, courseID)
}

func (s *CourseService) CalculateCourseDuration(ctx context.Context, courseID uuid.UUID) (string, error) {
	totalDurations, err := s.repo.GetLessondurationsFromCourseID(ctx, courseID)
	if err != nil {
		return "", err
	}
	var total time.Duration
	for _, d := range totalDurations {
		duration, err := time.ParseDuration(*d)
		if err != nil {
			fmt.Printf("Invalid duration: %s\n", *d)
			continue
		}
		total += duration
	}
	hours := int(total.Hours())
	minutes := int(total.Minutes()) % 60
	seconds := int(total.Seconds()) % 60

	totalTimeinStringtring := fmt.Sprintf("%dh%dm%ds", hours, minutes, seconds)

	return totalTimeinStringtring, nil
}
func (s *CourseService) UpdateCourseRating(ctx context.Context) error {

	courseRating, err := s.RatingService.GetCourseRating(ctx)

	if err != nil {

		return err
	}
	for _, courses := range courseRating {

		err = s.repo.UpdateCourseRating(ctx, courses)
		if err != nil {

			return err
		}

	}

	return nil

}
func (s *CourseService) UpdateEnrolledStudents(ctx context.Context, courseID uuid.UUID) error {
	return s.repo.UpdateEnrolledStudents(ctx, courseID)
}

func (s *CourseService) GetLanguagesAndCategories(ctx context.Context) ([]*domain.Language, []*domain.CourseCategory, error) {
	langs, err := s.repo.GetLanguages(ctx)
	if err != nil {
		return nil, nil, err
	}

	cats, err := s.repo.GetCourseCategories(ctx)
	if err != nil {
		return nil, nil, err
	}

	return langs, cats, nil
}

func (s *CourseService) GetAllCourseByInstructorID(ctx context.Context, instructorID uuid.UUID, size, page uint64) ([]*domain.CourseList, error) {

	courses, err := s.repo.GetAllCourseByInstructorID(ctx, instructorID, size, page)
	if err != nil {
		return nil, err
	}
	for _, course := range courses {
		course.Revenue = float64(course.Price * float64(course.EnrolledStudentCount))
	}
	return courses, err

}
func (s *CourseService) GetCourseReviews(ctx context.Context, courseID uuid.UUID) ([]*domain.Review, error) {
	return s.repo.GetCourseReviews(ctx, courseID)

}
func (s *CourseService) GetInstructorStats(ctx context.Context, userID uuid.UUID) (*domain.Instructor, error) {
	return s.repo.GetInstructorStats(ctx, userID)

}

func (s *CourseService) GetReviewAndInstructorStats(ctx context.Context, courseID uuid.UUID) (*domain.ReviewAndStats, error) {
	instructorStats, err := s.repo.GetInstructorStats(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get instructor ID: %w", err)
	}
	reviews, err := s.repo.GetCourseReviews(ctx, courseID)
	if err != nil {
		return nil, fmt.Errorf("failed to get course reviews: %w", err)
	}
	return &domain.ReviewAndStats{
		Reviews:    reviews,
		Instructor: instructorStats,
	}, nil

}
func (s *CourseService) GetCourseListForAdmin(ctx context.Context) ([]*domain.CourseListForAdmin, error) {
	return s.repo.GetCourseListForAdmin(ctx)
}
