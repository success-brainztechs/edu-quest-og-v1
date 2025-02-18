package repository

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"

	"main.go/internal/adapter/storage/postgres"
	"main.go/internal/core/domain"
)

type EnrollmentRepository struct {
	DB *postgres.DB
}

func NewEnrollmentRepository(db *postgres.DB) *EnrollmentRepository {
	return &EnrollmentRepository{DB: db}
}

func (er *EnrollmentRepository) InsertEnrolledStudent(ctx context.Context, enrolledstudent *domain.Enrollments) (*domain.Enrollments, error) {

	query, args, err := sq.
		Insert("enrollments").
		Columns("id", "course_id", "user_id", "created_at", "updated_at").
		Values(enrolledstudent.ID, enrolledstudent.CourseID, enrolledstudent.UserID, time.Now(), time.Now()).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err

	}

	err = er.DB.QueryRow(ctx, query, args...).Scan(&enrolledstudent.ID)
	if err != nil {
		return nil, err
	}
	return enrolledstudent, nil
}
