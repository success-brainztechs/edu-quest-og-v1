package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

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
func (cr *CourseRepository) GetCourseByID(ctx context.Context, courseID uuid.UUID) (*domain.Courses, error) {
	var course domain.Courses

	query, args, err := sq.
		Select("id", "title", "description", "level", "cover_image", "category_id").
		From("courses").
		Where(sq.Eq{"id": courseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&course.ID,
		&course.CourseTitle,
		&course.CourseDescription,
		&course.CourseLevel,
		&course.CoverImage,
		&course.Category,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrDataNotFound
		}
		return nil, err
	}
	fmt.Println("Fetched Course:", course)
	return &course, nil
}

func (cr *CourseRepository) UpdateCourse(ctx context.Context, course *domain.Courses) (*domain.Courses, error) {

	title := nullString(course.CourseTitle)
	description := nullString(course.CourseDescription)
	category_id := nullUUID(course.Category)
	level := nullString(course.CourseLevel)
	cover_image := nullString(course.CoverImage)

	query, args, err := sq.Update("courses").
		Set("title", sq.Expr("COALESCE(?, title)", title)).
		Set("description", sq.Expr("COALESCE(?, description)", description)).
		Set("category_id", sq.Expr("COALESCE(?, category_id)", category_id)).
		Set("level", sq.Expr("COALESCE(?, level)", level)).
		Set("cover_image", sq.Expr("COALESCE(?, cover_image)", cover_image)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": course.ID}).
		Suffix("RETURNING id, title, description, category_id, level, cover_image").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	fmt.Println("Update SQL:", query, "Args:", args)

	row := cr.DB.QueryRow(ctx, query, args...)
	if err := row.Scan(
		&course.ID,
		&course.CourseTitle,
		&course.CourseDescription,
		&course.Category,
		&course.CourseLevel,
		&course.CoverImage,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("course not found; update failed")
		}
		return nil, fmt.Errorf("database execution error: %w", err)
	}

	return course, nil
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

func (cr *CourseRepository) GetDetailCourse(ctx context.Context, userID, courseID uuid.UUID) (*domain.CourseDetail, error) {
	query, args, err := sq.
		Select("c.id", "c.title", "c.level", "c.cover_image", "ch.status", "ch.id", "ch.title", "ch.description", "cat.name", "l.id", "l.lesson_type", "l.video_id", "l.pdf_id", "l.quiz_id", "v.video_url", "v.title", "p.pdf_url", "p.title").
		From("courses c").
		Join("course_category AS cat ON cat.id = c.category_id").
		LeftJoin("chapters AS ch ON ch.course_id=c.id").
		LeftJoin("lessons As l on l.chapter_id=ch.id").
		LeftJoin("videos As v on v.lesson_id=l.id").
		LeftJoin("pdf As p on p.lesson_id=l.id").
		Where(sq.And{
			sq.Eq{"c.id": courseID},
			sq.Eq{"c.created_by": userID},
		}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	fmt.Println(query)
	fmt.Println(args)

	rows, err := cr.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var courseDetail *domain.CourseDetail
	var chapters []domain.Chapters
	var lesson []domain.Lessons
	var video []*domain.Video
	var pdf []*domain.Pdf

	for rows.Next() {
		var (
			courseID           uuid.UUID
			courseTitle        string
			courseLevel        string
			coverImage         string
			categoryName       string
			chapterID          uuid.NullUUID
			chapterTitle       sql.NullString
			chapterDescription sql.NullString
			chapterStatus      sql.NullString
			lessonId           uuid.NullUUID
			lessonType         sql.NullString
			videoID            uuid.NullUUID
			pdfID              uuid.NullUUID
			quizID             uuid.NullUUID
			videoUrl           sql.NullString
			videoTitle         sql.NullString
			pdfUrl             sql.NullString
			pdfTitle           sql.NullString
		)

		// Scan the row into variables
		if err := rows.Scan(
			&courseID,
			&courseTitle,
			&courseLevel,
			&coverImage,
			&categoryName,
			&chapterID,
			&chapterTitle,
			&chapterDescription,
			&chapterStatus,
			&lessonId,
			&lessonType,
			&videoID,
			&pdfID,
			&quizID,
			&videoUrl,
			&videoTitle,
			&pdfUrl,
			&pdfTitle,
		); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		// Initialize the courseDetail struct only once
		if courseDetail == nil {
			courseDetail = &domain.CourseDetail{
				Courses: domain.Courses{
					ID:          courseID,
					CourseTitle: courseTitle,
					CourseLevel: courseLevel,
					CoverImage:  coverImage,
				},
				CategoryName: categoryName,
				Chapter:      []domain.Chapters{},
				Lesson:       []domain.Lessons{},
				Video:        []*domain.Video{},
				Pdf:          []*domain.Pdf{},
			}
		}

		// If the chapter exists, append it to the chapters slice
		if chapterID.Valid {
			chapters = append(chapters, domain.Chapters{
				ID:          chapterID.UUID,
				CourseID:    courseID,
				Title:       chapterTitle.String,
				Description: chapterDescription.String,
				Status:      chapterStatus.String,
			})

		}
		if lessonId.Valid {
			lesson = append(lesson, domain.Lessons{
				ID:         lessonId.UUID,
				LessonType: lessonType.String,
			})
		}
		if videoID.Valid {
			video = append(video, &domain.Video{
				Id:    videoID.UUID,
				Title: videoTitle.String,
			})
		}
		if pdfID.Valid {
			pdf = append(pdf, &domain.Pdf{
				Id:    pdfID.UUID,
				Title: pdfTitle.String,
			})
		}

	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	if courseDetail == nil {
		return nil, fmt.Errorf("course not found or unauthorized")
	}

	courseDetail.Chapter = chapters
	courseDetail.Lesson = lesson
	courseDetail.Video = video
	courseDetail.Pdf = pdf

	return courseDetail, nil
}
