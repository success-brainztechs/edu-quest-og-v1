package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type EnrollmentService struct {
	repo       port.EnrollmentRepository
	lessonRepo port.EnrollmentLessonRepository
}

func NewEnrollmentService(Repo port.EnrollmentRepository, lrepo port.EnrollmentLessonRepository) *EnrollmentService {
	return &EnrollmentService{repo: Repo, lessonRepo: lrepo}
}

func (Ens *EnrollmentService) Enroll(ctx context.Context, e *domain.Enrollments) (*domain.Enrollments, error) {

	e.ID = uuid.New()

	ess, err := Ens.repo.InsertEnrolledStudent(ctx, e)

	if err != nil {
		return nil, err
	}

	return ess, nil

}

// func (Ens *EnrollmentService) InsertInEnrollmentLesson(ctx context.Context, ed *domain.EnrollmentLesson) (*domain.EnrollmentLesson, error) {
// 	ed.ID = uuid.New()
// 	enrollmetId, err := Ens.repo.GetEnrollmentIdByCourseIdAndUserID(ctx, ed.CourseID, ed.UserID)
// 	if err != nil {
// 		return nil, err
// 	}
// 	ed.EnrollmentID = enrollmetId
// }

func (Ens *EnrollmentService) IsStudentEnrolled(ctx context.Context, courseID, userID uuid.UUID) error {

	b, err := Ens.repo.GetEnrolledStudentIDByCourseId(ctx, courseID, userID)

	if err != nil {
		return err
	}

	if !b {
		return errors.New("student not enrolled")
	}

	return nil

}
func (Ens *EnrollmentService) GetAllCourseListforEnrolledStudent(ctx context.Context, userID uuid.UUID, page, size uint64) ([]*domain.CourseList, int, error) {

	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 9
	}

	return Ens.repo.GetCourseListOfEnrolledCourses(ctx, userID, page, size)

}

func (ens *EnrollmentService) GetCourseCountOfEnrolledStudent(ctx context.Context, userID uuid.UUID) (int, error) {
	return ens.repo.GetCourseCountOfEnrolledStudent(ctx, userID)
}
