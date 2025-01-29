package repository

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"

	"main.go/internal/adapter/storage/postgres"
	"main.go/internal/core/domain"
)

type CourseRepository struct {
	DB *postgres.DB
}

func NewCourseRepository(db *postgres.DB) *CourseRepository {
	return &CourseRepository{DB: db}
}

func (cr *CourseRepository) CreateCourse(ctx context.Context, course *domain.CourseAggegate) (*domain.CourseAggegate, error) {
	query, args, err := sq.
		Insert("courses").
		Columns("id", "title", "description", "level", "cover_image", "created_by", "category_id", "created_at", "updated_at").
		Values(course.Courses.ID, course.Courses.CourseTitle, course.Courses.CourseDescription, course.Courses.CourseLevel, course.Courses.CoverImage, course.Courses.CreatedBy, course.Courses.Category, course.Courses.CreatedAt, course.Courses.UpdatedAt).
		Suffix("RETURNING id, title, description, level, cover_image, created_by,category_id,created_at,updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&course.Courses.ID,
		&course.Courses.CourseTitle,
		&course.Courses.CourseDescription,
		&course.Courses.CourseLevel,
		&course.Courses.CoverImage,
		&course.Courses.CreatedBy,
		&course.CourseCategory.ID,
		&course.Courses.CreatedAt,
		&course.Courses.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	return course, nil

}

func (cr *CourseRepository) GetCategoryIdByCategoryName(ctx context.Context, coursecategory string) (uuid.UUID, error) {
	query, args, err := sq.
		Select("id").
		From("course_category").
		Where(sq.Eq{"name": coursecategory}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return uuid.Nil, err
	}
	var categoryId uuid.UUID
	err = cr.DB.QueryRow(ctx, query, args...).Scan(&categoryId)
	return categoryId, err

}
func (cr *CourseRepository) GetCourseIDByURI(ctx context.Context, courseId uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Select("id").
		From("courses").
		Where(sq.Eq{"id": courseId}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return uuid.Nil, err
	}

	var course_id uuid.UUID
	err = cr.DB.QueryRow(ctx, query, args...).Scan(&course_id)
	return course_id, err
}

func (cr *CourseRepository) GetCourse(ctx context.Context, course *domain.Courses) ([]*domain.Courses, error) {
	query, args, err := sq.
		Select("id", "title", "status").
		From("courses").
		Where(sq.Eq{"created_by": course.CreatedBy}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := cr.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var courses []*domain.Courses
	for rows.Next() {
		c := &domain.Courses{}
		if err := rows.Scan(&c.ID, &c.CourseTitle, &c.Status); err != nil {
			return nil, err
		}
		courses = append(courses, c)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return courses, nil
}
