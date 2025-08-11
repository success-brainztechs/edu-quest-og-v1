package service

import (
	"context"
	"fmt"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type EnrollmentService struct {
	user         port.UserService
	courseRepo   port.CourseRepository
	repo         port.EnrollmentRepository
	lessonRepo   port.EnrollmentLessonRepository
	EmailService port.EmailService
}

func NewEnrollmentService(us port.UserService, Course port.CourseRepository, Repo port.EnrollmentRepository, lrepo port.EnrollmentLessonRepository, es port.EmailService) *EnrollmentService {
	return &EnrollmentService{
		user:         us,
		courseRepo:   Course,
		repo:         Repo,
		lessonRepo:   lrepo,
		EmailService: es}
}

func (Ens *EnrollmentService) Enroll(ctx context.Context, e *domain.Enrollments, cp *domain.UserCourseProgress) (*domain.Enrollments, *domain.UserCourseProgress, error) {

	e.ID = uuid.New()
	cp.Id = uuid.New()
	ess, cps, err := Ens.repo.InsertEnrolledStudent(ctx, e, cp)

	if err != nil {
		fmt.Println("error 1")
		return nil, nil, err
	}
	err = Ens.courseRepo.UpdateEnrolledStudents(ctx, cp.CourseID)
	if err != nil {
		fmt.Println("error 1")
		return nil, nil, err
	}
	courseWithInstructorDetail, err := Ens.courseRepo.GetCourseWithInstructorByID(ctx, cp.CourseID)
	if err != nil {

		fmt.Println("error 12")
		return nil, nil, err
	}
	courseDetail, err := Ens.courseRepo.GetCourseByID(ctx, cp.CourseID)
	if err != nil {

		fmt.Println("error 13")
		return nil, nil, err
	}
	StudentDetail, _, err := Ens.user.GetProfile(ctx, &e.UserID)
	if err != nil {

		fmt.Println("error 14")
		return nil, nil, err
	}
	err = Ens.EmailService.CourseEnrollementEmailForStudent(StudentDetail, courseDetail)
	if err != nil {

		fmt.Println("error 142")
		return nil, nil, err
	}
	err = Ens.EmailService.CourseEnrollementEmailForInstructor(courseWithInstructorDetail)
	if err != nil {

		fmt.Println("error 15")
		return nil, nil, err
	}

	return ess, cps, nil

}

func (Ens *EnrollmentService) IsStudentEnrolled(ctx context.Context, userID, courseId uuid.UUID) error {

	b, err := Ens.repo.GetEnrolledStudentIDByCourseId(ctx, courseId, userID)

	if err != nil {
		return err
	}

	if !b {
		return domain.ErrStudentNotEnrolled
	}

	return nil

}
func (Ens *EnrollmentService) GetAllCourseListforEnrolledStudent(ctx context.Context, userID uuid.UUID, page, size uint64, filter string) ([]*domain.CourseListForEnrolledStudent, int, error) {

	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 9
	}

	return Ens.repo.GetCourseListOfEnrolledCourses(ctx, userID, page, size, filter)

}

func (ens *EnrollmentService) GetCountOfEnrolledStudent(ctx context.Context, courseId uuid.UUID) (int, error) {
	return ens.repo.GetCountOfEnrolledStudent(ctx, courseId)
}

func (ens *EnrollmentService) GetCountOfEnrolledActiveCompletedCourse(ctx context.Context, userID uuid.UUID) (*domain.CourseCount, error) {
	activeCourse, err := ens.repo.GetActiveCourse(ctx, userID)
	if err != nil {
		return nil, err
	}
	completedCourse, err := ens.repo.GetCountOfCompeltedCourse(ctx, userID)
	if err != nil {
		return nil, err
	}
	enrolledCourse, err := ens.repo.GetCountOfEnrolledCourse(ctx, userID)
	if err != nil {
		return nil, err
	}
	courseCount := &domain.CourseCount{
		ActiveCourse:    activeCourse,
		CompletedCourse: completedCourse,
		EnrolledCourse:  enrolledCourse,
	}
	return courseCount, nil
}
