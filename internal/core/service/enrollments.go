package service

import (
	"context"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type EnrollmentService struct {
	repo port.EnrollmentRepository
}

func NewEnrollmentService(Repo port.EnrollmentRepository) *EnrollmentService {
	return &EnrollmentService{repo: Repo}
}

func (Ens *EnrollmentService) Enroll(ctx context.Context, e *domain.Enrollments) (*domain.Enrollments, error) {

	e.ID = uuid.New()

	ess, err := Ens.repo.InsertEnrolledStudent(ctx, e)

	if err != nil {
		return nil, err
	}

	return ess, nil

}
