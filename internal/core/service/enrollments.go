package service

import (
	"context"
	"errors"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type EnrollmentService struct {
	repo       port.EnrollmentRepository
	lessonRepo port.EnrollmentLessonRepository
}

func NewEnrollmentService(Repo port.EnrollmentRepository, lrepo port.EnrollmentLessonRepository) *EnrollmentService {
	return &EnrollmentService{repo: Repo, lessonRepo: lrepo}
}

func (Ens *EnrollmentService) Enroll(ctx context.Context, e *domain.Enrollments, cp *domain.User_Course_Progress) (*domain.Enrollments, *domain.User_Course_Progress, error) {

	e.ID = uuid.New()
	cp.Id = uuid.New()
	ess, cps, err := Ens.repo.InsertEnrolledStudent(ctx, e, cp)

	if err != nil {
		return nil, nil, err
	}

	return ess, cps, nil

}

// func (Ens *EnrollmentService) InsertInEnrollmentLesson(ctx context.Context, ed *domain.EnrollmentLesson) (*domain.EnrollmentLesson, error) {
// 	ed.ID = uuid.New()
// 	enrollmetId, err := Ens.repo.GetEnrollmentIdByCourseIdAndUserID(ctx, ed.CourseID, ed.UserID)
// 	if err != nil {
// 		return nil, err
// 	}
// 	ed.EnrollmentID = enrollmetId
// }

func (Ens *EnrollmentService) IsStudentEnrolled(ctx context.Context, userID, courseId uuid.UUID) error {

	b, err := Ens.repo.GetEnrolledStudentIDByCourseId(ctx, courseId, userID)

	if err != nil {
		return err
	}

	if !b {
		return errors.New("student not enrolled")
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
