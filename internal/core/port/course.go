package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

//go:generate mockgen -source=course.go -destination=mock/course.go -package=mock
type CourseRepository interface {
	GetCourseIDAndCreatedBy(ctx context.Context, courseId uuid.UUID) (*domain.CourseCreatedAndId, error)
	GetCategoryIdByCategoryName(ctx context.Context, coursecategory string) (uuid.UUID, error)
	CreateCourse(ctx context.Context, course *domain.CourseAggegate) (*domain.CourseAggegate, error)
	IsCourseTitleExists(ctx context.Context, title string, createdBy uuid.UUID) (bool, error)
	GetCourse(ctx context.Context, course *domain.Courses) ([]*domain.Courses, error)
	UpdateCourse(ctx context.Context, course *domain.Courses) (*domain.Courses, error)
	GetCourseByID(ctx context.Context, courseID uuid.UUID) (*domain.Courses, error)
	GetDetailCourse(ctx context.Context, courseID, userID uuid.UUID) (*domain.CourseDetails, error)
	DeleteCourseByID(ctx context.Context, courseID uuid.UUID) error
	GetCategoryName(ctx context.Context) ([]domain.CategoryList, error)
	GetInstructorNameOfPublishedCourse(ctx context.Context) ([]*domain.InstructorList, error)
	GetCourseDetailsForStudent(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error)
	GetChapterCount(ctx context.Context, course_id uuid.UUID) (int, error)
	GetOneCourse(ctx context.Context, courseID uuid.UUID) (*domain.CourseList, error)
	GetAllCourse(ctx context.Context, categoryIDs []string, usersIDs []string, page, size uint64, searchTerm string) ([]*domain.CourseList, int, error)
	GetCourseDetailsForEnrolledStudent(ctx context.Context, userId, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error)
	GetCourseWithInstructorByID(ctx context.Context, courseID uuid.UUID) (*domain.CourseWithInstructor, error)
	GetInstructorDetailByCourseID(ctx context.Context, courseID uuid.UUID) (*domain.Profile, error)
	UpdateCourseDuration(ctx context.Context, duration string, courseID uuid.UUID) error
	GetLessondurationsFromCourseID(ctx context.Context, courseID uuid.UUID) ([]*string, error)
	UpdateCourseRating(ctx context.Context, rating *domain.CourseRating) error
	UpdateEnrolledStudents(ctx context.Context, courseID uuid.UUID) error
	GetLanguages(ctx context.Context) ([]*domain.Language, error)
	GetCourseCategories(ctx context.Context) ([]*domain.CourseCategory, error)
	GetAllCourseByInstructorID(ctx context.Context, instructorID uuid.UUID, size, page uint64) ([]*domain.CourseList, error)
	GetCourseDurationFromCourseID(ctx context.Context, courseID uuid.UUID) (string, error)
	GetCourseReviews(ctx context.Context, courseID uuid.UUID) ([]*domain.Review, error)
	GetInstructorStats(ctx context.Context, CourseID uuid.UUID) (*domain.Instructor, error)
	GetCoursePrice(ctx context.Context, courseID uuid.UUID) (*float64, error)
	GetCourseListForAdmin(ctx context.Context) ([]*domain.CourseListForAdmin, error)
	GetCourseDetailsForAdmin(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForAdmin, error)
	UpdateCoursePrice(ctx context.Context, pricing *domain.Price) (*domain.Price, error)
	UpdateCourseStatus(ctx context.Context, status string, courseID uuid.UUID) (*domain.CourseStatus, error)
	UpdateCourseStatusByAdmin(ctx context.Context, c domain.CourseStatus) (*domain.CourseStatus, error)
	GetCourseStatus(ctx context.Context, courseID uuid.UUID) (*domain.CourseStatus, error)
	UpdateCourseUpdatedAt(ctx context.Context, courseID uuid.UUID) error
	GetCourseListForAdminPagination(ctx context.Context, searchTerm string, page, size uint64) ([]*domain.CourseListForAdmin, int, error)
	GetCountOfPendingReviewCourses(ctx context.Context) (int, error)
	GetTotalEnrollments(ctx context.Context, instructorID uuid.UUID) (int, error)
	GetNotStartedCount(ctx context.Context, instructorID uuid.UUID) (int, error)
	GetInProgressCount(ctx context.Context, instructorID uuid.UUID) (int, error)
	GetCompletedCount(ctx context.Context, instructorID uuid.UUID) (int, error)
	GetActiveStudentCount(ctx context.Context, instructorID uuid.UUID) (int, error)
	GetCourseProgressStatsForStudent(ctx context.Context, studentID uuid.UUID) (*domain.CourseProgressStatsForStudent, error)
	CountCourseRatingSubmissions(ctx context.Context, courseID uuid.UUID) (int64, error)
	GetAllCourseCursor(ctx context.Context, categoryIDs []string, usersIDs []string, limit uint64, searchTerm, cursorCreatedAt string, cursorID string) ([]*domain.CourseList, error)
	GetCoursePricingType(ctx context.Context, courseID uuid.UUID) (*string, error)
}
type CourseService interface {
	RegisterCourse(ctx context.Context, course *domain.CourseAggegate, meta *domain.Meta) (*domain.CourseAggegate, error)
	GetCourse(ctx context.Context, c *domain.Courses) ([]domain.CourseListAggregate, error)
	GetDetailCourse(ctx context.Context, userID, courseID uuid.UUID) (*domain.CourseDetails, error)
	AssistNewLessonInsertion(ctx context.Context, lesson *domain.UpdateLessonAggregate, chapterId uuid.UUID) (*domain.UpdateLessonAggregate, error)
	AssistOldLessonUpdation(ctx context.Context, lesson *domain.UpdateLessonAggregate, chapterId uuid.UUID) (*domain.UpdateLessonAggregate, error)
	UpdateAllCourseChapters(ctx context.Context, allChapterAggregate *domain.UpdateCourseContentAggregate, userId uuid.UUID) (*domain.UpdateCourseContentAggregate, error)
	UpdateCompleteCourse(ctx context.Context, c *domain.Courses, courseCategory string, allChapterAggregate *domain.UpdateCourseContentAggregate, price *domain.Price, userId uuid.UUID, courseID uuid.UUID, meta *domain.Meta) error
	UpdateCourse(ctx context.Context, c *domain.Courses, courseCategory string, meta *domain.Meta) (*domain.Courses, error)
	DeleteCourse(ctx context.Context, courseId uuid.UUID, meta *domain.Meta) error
	GetCategoryName(ctx context.Context) ([]domain.CategoryList, error)
	GetInstructorNameOfPublishedCourse(ctx context.Context) ([]*domain.InstructorList, error)
	GetCourseDetailsForStudent(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error)
	GetOneCourse(ctx context.Context, courseID uuid.UUID) (*domain.CourseList, error)
	GetCourseDetailsForEnrolledStudent(ctx context.Context, courseID, userID uuid.UUID) (*domain.CourseDetailsForStudent, error)
	GetAllCourse(ctx context.Context, categoryParam, userParam string, page, size uint64, searchstring string) ([]*domain.CourseList, int, error)
	GetInstructorDetailByCourseID(ctx context.Context, courseID uuid.UUID) (*domain.Profile, error)
	GetCourseByID(ctx context.Context, courseID uuid.UUID) (*domain.Courses, error)
	GetCourseWithInstructorByID(ctx context.Context, courseID uuid.UUID) (*domain.CourseWithInstructor, error)
	UpdateCourseDuration(ctx context.Context, duration string, courseID uuid.UUID) error
	CalculateCourseDuration(ctx context.Context, courseID uuid.UUID) (string, error)
	UpdateCourseRating(ctx context.Context) error
	UpdateEnrolledStudents(ctx context.Context, courseID uuid.UUID) error
	GetLanguagesAndCategories(ctx context.Context) ([]*domain.Language, []*domain.CourseCategory, error)
	GetAllCourseByInstructorID(ctx context.Context, instructorID uuid.UUID, size, page uint64) ([]*domain.CourseList, error)
	GetCourseReviews(ctx context.Context, courseID uuid.UUID) ([]*domain.Review, error)
	GetInstructorStats(ctx context.Context, CourseID uuid.UUID) (*domain.Instructor, error)
	GetReviewAndInstructorStats(ctx context.Context, courseID uuid.UUID) (*domain.ReviewAndStats, error)
	UpdateCourseStatusByAdmin(ctx context.Context, c domain.CourseStatus, meta *domain.Meta) error
	GetCourseListForAdmin(ctx context.Context) ([]*domain.CourseListForAdmin, error)
	GetCourseDetailsForAdmin(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForAdmin, error)
	UpdateCoursePrice(ctx context.Context, pricing *domain.Price, meta *domain.Meta) error
	UpdateCourseStatusByInstructor(ctx context.Context, cs *domain.CourseStatusByInstructor, meta *domain.Meta) error
	UpdateCourseUpdatedAt(ctx context.Context, courseID uuid.UUID) error
	GetCourseCategories(ctx context.Context) ([]*domain.CourseCategory, error)
	GetCourseListForAdminPagination(ctx context.Context, searchTerm string, page, size uint64) ([]*domain.CourseListForAdmin, int, error)
	GetAllCourseCursor(ctx context.Context, categoryParam, userParam, searchTerm, cursor string, limit uint64) (*domain.PaginatedCoursesResponse, error)
	GetCourseIDAndCreatedBy(ctx context.Context, courseId uuid.UUID) (*domain.CourseCreatedAndId, error)
	GetInstructorCourseStats(ctx context.Context, instructorID uuid.UUID) (*domain.CourseStats, error)
	GetCourseProgressStatsForStudent(ctx context.Context, studentID uuid.UUID) (*domain.CourseProgressStatsForStudent, error)
}
