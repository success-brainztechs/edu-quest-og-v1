package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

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
		Where("deleted_at IS NULL").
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
		Where("deleted_at IS NULL").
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
	var deleted_at sql.NullTime

	query, args, err := sq.
		Select("id", "title", "description", "level", "cover_image", "category_id", "deleted_at").
		From("courses").
		Where(sq.Eq{"id": courseID}).
		Where("deleted_at IS NULL").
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
		&deleted_at,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrDataNotFound
		}
		return nil, err
	}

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
		Where("deleted_at IS NULL").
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

func (cr *CourseRepository) UpdateCourseStatus(ctx context.Context, status string, courseID uuid.UUID) error {
	query, args, err := sq.
		Update("courses").
		Set("status", status).
		Where(sq.Eq{"id": courseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}
	_, execErr := cr.DB.Exec(ctx, query, args...)
	if execErr != nil {
		return execErr
	}
	return nil

}

func (cr *CourseRepository) GetDetailCourse(ctx context.Context, userID, courseID uuid.UUID) (*domain.CourseDetails, error) {
	query, args, err := sq.
		Select(
			"c.id", "c.title", "c.level", "c.cover_image", "c.description", "c.status", "cat.name",
			"ch.id", "ch.title", "ch.description", "ch.chapter_order", "ch.status",
			"l.id", "l.lesson_type", "l.lesson_order", "l.video_id", "l.pdf_id", "l.quiz_id",
			"v.video_url", "v.title",
			"p.pdf_url", "p.title",
		).
		From("courses c").
		Join("COURSE_CATEGORY CAT ON CAT.ID = C.CATEGORY_ID").
		LeftJoin("CHAPTERS CH ON CH.COURSE_ID = C.ID AND CH.DELETED_AT IS NULL").
		LeftJoin("LESSONS L ON L.CHAPTER_ID = CH.ID AND L.DELETED_AT IS NULL").
		LeftJoin("VIDEOS V ON V.LESSON_ID = L.ID AND V.DELETED_AT IS NULL").
		LeftJoin("PDF P ON P.LESSON_ID = L.ID AND P.DELETED_AT IS NULL").
		Where(sq.And{
			sq.Eq{"c.id": courseID},
			sq.Eq{"c.created_by": userID},
		}).
		OrderBy("ch.chapter_order ASC", "l.lesson_order ASC").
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

	var courseDetail *domain.CourseDetails
	chapterMap := make(map[uuid.UUID]*domain.ChapterAggregate)

	for rows.Next() {
		var (
			courseID uuid.UUID

			courseTitle        string
			courseLevel        string
			coverImage         string
			courseStatus       string
			courseDescription  string
			categoryName       string
			chapterID          uuid.NullUUID
			chapterTitle       sql.NullString
			chapterDescription sql.NullString
			chapterOrder       sql.NullInt16
			chapterStatus      sql.NullString
			lessonId           uuid.NullUUID
			lessonType         sql.NullString
			lessonOrder        sql.NullInt16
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
			&courseDescription,
			&courseStatus,
			&categoryName,
			&chapterID,
			&chapterTitle,
			&chapterDescription,
			&chapterOrder,
			&chapterStatus,
			&lessonId,
			&lessonType,
			&lessonOrder,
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

		if courseDetail == nil {
			courseDetail = &domain.CourseDetails{
				CourseAggegate: domain.CourseAggegate{
					Courses: domain.Courses{
						ID: courseID,

						CourseTitle:       courseTitle,
						CourseLevel:       courseLevel,
						CoverImage:        coverImage,
						CourseDescription: courseDescription,
						Status:            courseStatus,
					},
					CourseCategory: &domain.CourseCategory{
						Name: categoryName,
					},
				},
				Chapters: []domain.ChapterAggregate{},
			}

		}

		// If the chapter exists, append it to the chapters slice
		if chapterID.Valid {
			if _, exists := chapterMap[chapterID.UUID]; !exists {
				chapterMap[chapterID.UUID] = &domain.ChapterAggregate{

					Chapters: domain.Chapters{
						ID:          chapterID.UUID,
						CourseID:    courseID,
						Title:       chapterTitle.String,
						Description: chapterDescription.String,
						Status:      chapterStatus.String,
						Order:       int(chapterOrder.Int16),
					},
					Lessons: []domain.LessonAggregate{},
				}
			}
			if lessonId.Valid {
				if _, exists := chapterMap[chapterID.UUID]; exists {

					lessonAgg := domain.LessonAggregate{
						Lessons: domain.Lessons{
							ID:         lessonId.UUID,
							LessonType: lessonType.String,
							Order:      int(lessonOrder.Int16),
						},
					}

					if videoID.Valid {
						lessonAgg.Video = &domain.Video{
							Id:       videoID.UUID,
							Title:    videoTitle.String,
							VideoUrl: videoUrl.String,
						}

					}
					if pdfID.Valid {
						lessonAgg.Pdf = &domain.Pdf{
							Id:     pdfID.UUID,
							Title:  pdfTitle.String,
							PdfUrl: pdfUrl.String,
						}
					}

					chapterMap[chapterID.UUID].Lessons = append(chapterMap[chapterID.UUID].Lessons, lessonAgg)
				}
			}

		}

	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	if courseDetail == nil {
		return nil, fmt.Errorf("course not found or unauthorized")
	}

	for _, ch := range chapterMap {
		courseDetail.Chapters = append(courseDetail.Chapters, *ch)
	}

	return courseDetail, nil
}

func (cr *CourseRepository) DeleteCourseByID(ctx context.Context, courseID uuid.UUID) error {

	tx, err := cr.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	query, args, err := sq.
		Update("courses").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": courseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return err
	}

	_, err = cr.DB.Exec(ctx, query, args...)
	if err != nil {

		return err
	}
	ch_query, args, err := sq.
		Update("chapters").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"course_id": courseID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {

		return err
	}

	_, err = cr.DB.Exec(ctx, ch_query, args...)
	if err != nil {

		return err
	}

	lquery, args, err := sq.
		Update("lessons").
		Set("deleted_at", time.Now()).
		Where("chapter_id IN (SELECT id FROM chapters WHERE course_id = ?)", courseID).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {

		return err
	}

	_, err = cr.DB.Exec(ctx, lquery, args...)

	if err != nil {

		return err
	}

	vquery, args, err := sq.
		Update("videos").
		Set("deleted_at", time.Now()).
		Where("id IN (SELECT video_id FROM lessons WHERE chapter_id IN (Select id FROM chapters Where course_id = ?))", courseID).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {

		return err
	}

	_, err = cr.DB.Exec(ctx, vquery, args...)

	if err != nil {

		return err
	}

	pquery, args, err := sq.
		Update("pdf").
		Set("deleted_at", time.Now()).
		Where("id IN (SELECT pdf_id FROM lessons WHERE chapter_id IN (Select id FROM chapters Where course_id = ?))", courseID).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {

		return err
	}

	_, err = cr.DB.Exec(ctx, pquery, args...)

	if err != nil {

		return err
	}

	return nil

}

func (cr *CourseRepository) GetAllCourse(ctx context.Context, categoryIDs []string, usersIDs []string, page, size uint64) ([]*domain.CourseList, int, error) {
	var rating, price sql.NullString
	var totalCount int

	query := sq.
		Select(
			`c.id`,

			`c.title`,
			`c.price`,
			`c.cover_image`,
			`r.rating`,
			`CONCAT(p.firstname, ' ', p.lastname) AS full_name`,
			`CC.NAME`,
			`Count(*)Over() AS total_count`).
		From("courses AS c").
		LeftJoin("Course_Category AS CC ON CC.id = C.category_id").
		LeftJoin("users AS u ON u.id=c.created_by").
		LeftJoin("profile AS p ON p.user_id = u.id").
		LeftJoin("ratings AS r ON r.course_id = c.id").
		Where(sq.Eq{"c.status": "published"}).
		Where("c.deleted_at is NULL").
		OrderBy("c.CREATED_AT DESC").
		Limit(size).Offset((page - 1) * size)

	if len(categoryIDs) > 0 {
		query = query.Where(sq.Eq{"c.category_id": categoryIDs})
	}
	if len(usersIDs) > 0 {
		query = query.Where(sq.Eq{"c.created_by": usersIDs})

	}

	sqlQuery, args, err := query.PlaceholderFormat(sq.Dollar).ToSql()

	if err != nil {
		return nil, 0, err
	}
	rows, err := cr.DB.Query(ctx, sqlQuery, args...)

	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var courseList []*domain.CourseList

	//detailMap := make(map[uuid.UUID]*domain.CourseList)

	for rows.Next() {
		var course domain.CourseList

		// var(courseID uuid.UUID
		// courseTitle string
		// price  sql.NullString
		// cover_image

		// )
		// var course domain.CourseList

		err := rows.Scan(
			&course.ID,
			&course.CourseTitle,
			&price,
			&course.CoverImage,
			&rating,
			&course.Profile,
			&course.Category,
			&totalCount,
		)
		if err != nil {
			return nil, 0, err
		}
		courseList = append(courseList, &course)

	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}
	return courseList, totalCount, err

}

func (cr *CourseRepository) GetInstructorNameOfPublishedCourse(ctx context.Context) ([]*domain.InstructorList, error) {
	query, args, err := sq.
		Select("u.id,CONCAT(p.firstname, ' ', p.lastname) AS name, COUNT(*) as COUNT").
		From("COURSES AS C").
		Join("USERS AS U ON U.ID = C.CREATED_BY").
		Join("PROFILE AS P ON P.USER_ID = U.ID").
		Join("ROLE AS R ON R.ID = U.ROLE_ID	").
		Where(sq.Eq{"r.role_type": "ROLE_INSTRUCTOR"}).
		Where(sq.Eq{"c.status": "published"}).
		Where("c.deleted_at is NULL").
		GroupBy("name,u.id").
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

	var instructors []*domain.InstructorList

	for rows.Next() {
		var instructor domain.InstructorList
		err := rows.Scan(&instructor.UserID, &instructor.InstructorName, &instructor.Count)
		if err != nil {
			return nil, err
		}

		// Append the name to the list
		instructors = append(instructors, &instructor)
	}

	if len(instructors) == 0 {
		return nil, fmt.Errorf("no instructors found")
	}

	return instructors, nil
}
func (cr *CourseRepository) GetCategoryName(ctx context.Context) ([]domain.CategoryList, error) {
	query, args, err := sq.
		Select("cc.id", "cc.name", "COUNT(*) AS count").
		From("course_category AS cc").
		Join("courses AS c ON c.category_id = cc.id").
		Where(sq.Eq{"c.status": "published"}).
		Where("C.deleted_at IS NULL").
		GroupBy("cc.id", "cc.name").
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
	var categories []domain.CategoryList
	for rows.Next() {
		var category domain.CategoryList
		err := rows.Scan(&category.ID,
			&category.Name,
			&category.Count,
		)

		if err != nil {
			return nil, err
		}
		categories = append(categories, category)

	}

	return categories, nil

}

func (cr *CourseRepository) GetCourseDetailsForStudent(ctx context.Context, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error) {
	//var lastname sql.NullString

	query, args, err := sq.Select(
		"P.firstname",
		"P.lastname",
		"P.DESIGNATION",
		"P.USER_ID",
		"C.ID AS course_id",
		"C.TITLE",
		"C.LEVEL",
		"C.COVER_IMAGE",
		"C.DESCRIPTION",
		"C.STATUS",
		"CAT.NAME AS category_name",
		"CH.ID AS chapter_id",
		"CH.TITLE AS chapter_title",
		"CH.DESCRIPTION AS chapter_description",
		"CH.CHAPTER_ORDER",
		"CH.STATUS AS chapter_status",
		"L.ID AS lesson_id",
		"L.LESSON_TYPE",
		"L.LESSON_ORDER",
		"V.ID",
		"PDF.ID",
		"V.TITLE AS video_title",
		"PDF.TITLE AS pdf_title",
		"(SELECT COUNT(*) FROM CHAPTERS CH2 WHERE CH2.COURSE_ID = C.ID AND CH2.DELETED_AT IS NULL AND CH2.STATUS='published') AS total_chapter_count",
	).
		From("COURSES C").
		Join("USERS U ON U.ID = C.CREATED_BY AND U.DELETED_AT IS NULL").
		Join("PROFILE P ON P.USER_ID = U.ID AND P.DELETED_AT IS NULL").
		Join("COURSE_CATEGORY CAT ON CAT.ID = C.CATEGORY_ID").
		LeftJoin("CHAPTERS CH ON CH.COURSE_ID = C.ID AND CH.DELETED_AT IS NULL").
		LeftJoin("LESSONS L ON L.CHAPTER_ID = CH.ID AND L.DELETED_AT IS NULL").
		LeftJoin("VIDEOS V ON V.LESSON_ID = L.ID AND V.DELETED_AT IS NULL").
		LeftJoin("PDF PDF ON PDF.LESSON_ID = L.ID AND PDF.DELETED_AT IS NULL").
		Where(sq.Eq{"C.ID": courseID}).
		Where(sq.Eq{"CH.status": "published"}).
		OrderBy("CH.CHAPTER_ORDER ASC", "L.LESSON_ORDER ASC").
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

	var courseDetail *domain.CourseDetailsForStudent

	chapterMap := make(map[uuid.UUID]*domain.ChapterAggregate)

	for rows.Next() {
		var (
			firstname          string
			lastname           string
			designation        sql.NullString
			createdBy          uuid.UUID
			courseID           uuid.UUID
			courseTitle        string
			courseLevel        string
			coverImage         string
			courseStatus       string
			courseDescription  string
			categoryName       string
			chapterID          uuid.NullUUID
			chapterTitle       sql.NullString
			chapterDescription sql.NullString
			chapterOrder       sql.NullInt16
			chapterStatus      sql.NullString
			lessonId           uuid.NullUUID
			lessonType         sql.NullString
			lessonOrder        sql.NullInt16
			videoID            uuid.NullUUID
			pdfID              uuid.NullUUID
			videoTitle         sql.NullString
			pdfTitle           sql.NullString
			count              int
		)

		// Scan the row into variables
		if err := rows.Scan(
			&firstname,
			&lastname,
			&designation,
			&createdBy,
			&courseID,
			&courseTitle,
			&courseLevel,
			&coverImage,
			&courseDescription,
			&courseStatus,
			&categoryName,
			&chapterID,
			&chapterTitle,
			&chapterDescription,
			&chapterOrder,
			&chapterStatus,
			&lessonId,
			&lessonType,
			&lessonOrder,
			&videoID,
			&pdfID,
			&videoTitle,
			&pdfTitle,
			&count,
		); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		if courseDetail == nil {
			courseDetail = &domain.CourseDetailsForStudent{

				ChapterCount: count,

				Profile: &domain.Profile{
					FirstName:   firstname,
					LastName:    lastname,
					Designation: designation.String,
				},
				CourseAggegate: domain.CourseAggegate{
					Courses: domain.Courses{
						ID:                courseID,
						CreatedBy:         createdBy,
						CourseTitle:       courseTitle,
						CourseLevel:       courseLevel,
						CoverImage:        coverImage,
						CourseDescription: courseDescription,
						Status:            courseStatus,
					},
					CourseCategory: &domain.CourseCategory{
						Name: categoryName,
					},
				},
				Chapters: []domain.ChapterAggregate{},
			}

		}

		// If the chapter exists, append it to the chapters slice
		if chapterID.Valid {
			if _, exists := chapterMap[chapterID.UUID]; !exists {
				chapterMap[chapterID.UUID] = &domain.ChapterAggregate{

					Chapters: domain.Chapters{
						ID:          chapterID.UUID,
						CourseID:    courseID,
						Title:       chapterTitle.String,
						Description: chapterDescription.String,
						Status:      chapterStatus.String,
						Order:       int(chapterOrder.Int16),
					},
					Lessons: []domain.LessonAggregate{},
				}
			}
			if lessonId.Valid {
				if _, exists := chapterMap[chapterID.UUID]; exists {

					lessonAgg := domain.LessonAggregate{
						Lessons: domain.Lessons{
							ID:         lessonId.UUID,
							LessonType: lessonType.String,
							Order:      int(lessonOrder.Int16),
						},
					}

					if videoID.Valid {
						lessonAgg.Video = &domain.Video{
							Id:    videoID.UUID,
							Title: videoTitle.String,
						}

					}
					if pdfID.Valid {
						lessonAgg.Pdf = &domain.Pdf{
							Id:    pdfID.UUID,
							Title: pdfTitle.String,
						}
					}

					chapterMap[chapterID.UUID].Lessons = append(chapterMap[chapterID.UUID].Lessons, lessonAgg)
				}
			}

		}

	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	if courseDetail == nil {
		return nil, fmt.Errorf("course not found or unauthorized")
	}

	for _, ch := range chapterMap {
		courseDetail.Chapters = append(courseDetail.Chapters, *ch)
	}

	return courseDetail, nil
}
func (cr *CourseRepository) GetCourseDetailsForEnrolledStudent(ctx context.Context, userId, courseID uuid.UUID) (*domain.CourseDetailsForStudent, error) {

	query, args, err := sq.Select(
		"P.firstname",
		"P.lastname",
		"P.DESIGNATION",
		"C.ID AS course_id",
		"C.TITLE",
		"C.LEVEL",
		"C.COVER_IMAGE",
		"C.DESCRIPTION",
		"C.STATUS",
		"CAT.NAME AS category_name",
		"CH.ID AS chapter_id",
		"CH.TITLE AS chapter_title",
		"CH.DESCRIPTION AS chapter_description",
		"CH.CHAPTER_ORDER",
		"CH.STATUS AS chapter_status",
		"L.ID AS lesson_id",
		"L.LESSON_TYPE",
		"L.LESSON_ORDER",
		"V.ID",
		"V.Video_url",
		"PDF.ID",
		"PDF.pdf_url",
		"V.TITLE AS video_title",
		"PDF.TITLE AS pdf_title",
		"COALESCE(UP.IS_COMPLETED, FALSE)",
		"UCP.last_viewed_lesson_id AS last_viewed_lesson_id",
		"(SELECT COUNT(*) FROM CHAPTERS CH2 WHERE CH2.COURSE_ID = C.ID AND CH2.DELETED_AT IS NULL AND CH2.STATUS='published') AS total_chapter_count",
	).
		From("COURSES C").
		Join("USERS U ON U.ID = C.CREATED_BY AND U.DELETED_AT IS NULL").
		Join("PROFILE P ON P.USER_ID = U.ID AND P.DELETED_AT IS NULL").
		Join("COURSE_CATEGORY CAT ON CAT.ID = C.CATEGORY_ID").
		LeftJoin("CHAPTERS CH ON CH.COURSE_ID = C.ID AND CH.DELETED_AT IS NULL").
		LeftJoin("LESSONS L ON L.CHAPTER_ID = CH.ID AND L.DELETED_AT IS NULL").
		LeftJoin("VIDEOS V ON V.LESSON_ID = L.ID AND V.DELETED_AT IS NULL").
		LeftJoin("PDF PDF ON PDF.LESSON_ID = L.ID AND PDF.DELETED_AT IS NULL").
		LeftJoin("USER_LESSON_PROGRESS UP ON UP.LESSON_ID = L.ID AND UP.COURSE_ID = C.ID AND UP.USER_ID = ?", userId).
		LeftJoin(" USER_COURSE_PROGRESS UCP ON UCP.COURSE_ID = C.ID AND UCP.USER_ID  = ?", userId).
		Where(sq.Eq{"C.ID": courseID}).
		Where(sq.Eq{"Ch.status": "published"}).
		OrderBy("CH.CHAPTER_ORDER ASC", "L.LESSON_ORDER ASC").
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

	var courseDetail *domain.CourseDetailsForStudent

	chapterMap := make(map[uuid.UUID]*domain.ChapterAggregate)

	for rows.Next() {
		var (
			firstname             string
			lastname              string
			designation           sql.NullString
			courseID              uuid.UUID
			courseTitle           string
			courseLevel           string
			coverImage            string
			courseStatus          string
			courseDescription     string
			categoryName          string
			chapterID             uuid.NullUUID
			chapterTitle          sql.NullString
			chapterDescription    sql.NullString
			chapterOrder          sql.NullInt16
			chapterStatus         sql.NullString
			lessonId              uuid.NullUUID
			lessonType            sql.NullString
			lessonOrder           sql.NullInt16
			videoID               uuid.NullUUID
			videoUrl              sql.NullString
			pdfID                 uuid.NullUUID
			PdfUrl                sql.NullString
			videoTitle            sql.NullString
			pdfTitle              sql.NullString
			is_completed          bool
			last_viewed_lesson_id uuid.NullUUID
			count                 int
		)

		// Scan the row into variables
		if err := rows.Scan(
			&firstname,
			&lastname,
			&designation,
			&courseID,
			&courseTitle,
			&courseLevel,
			&coverImage,
			&courseDescription,
			&courseStatus,
			&categoryName,
			&chapterID,
			&chapterTitle,
			&chapterDescription,
			&chapterOrder,
			&chapterStatus,
			&lessonId,
			&lessonType,
			&lessonOrder,
			&videoID,
			&videoUrl,
			&pdfID,
			&PdfUrl,
			&videoTitle,
			&pdfTitle,
			&is_completed,
			&last_viewed_lesson_id,
			&count,
		); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		if courseDetail == nil {

			courseDetail = &domain.CourseDetailsForStudent{

				Last_viewed_lesson_id: last_viewed_lesson_id.UUID,
				ChapterCount:          count,

				Profile: &domain.Profile{
					FirstName:   firstname,
					LastName:    lastname,
					Designation: designation.String,
				},
				CourseAggegate: domain.CourseAggegate{
					Courses: domain.Courses{
						ID:                courseID,
						CourseTitle:       courseTitle,
						CourseLevel:       courseLevel,
						CoverImage:        coverImage,
						CourseDescription: courseDescription,
						Status:            courseStatus,
					},
					CourseCategory: &domain.CourseCategory{
						Name: categoryName,
					},
				},
				Chapters: []domain.ChapterAggregate{},
			}

		}

		// If the chapter exists, append it to the chapters slice
		if chapterID.Valid {
			if _, exists := chapterMap[chapterID.UUID]; !exists {
				chapterMap[chapterID.UUID] = &domain.ChapterAggregate{

					Chapters: domain.Chapters{
						ID:          chapterID.UUID,
						CourseID:    courseID,
						Title:       chapterTitle.String,
						Description: chapterDescription.String,
						Status:      chapterStatus.String,
						Order:       int(chapterOrder.Int16),
					},
					Lessons: []domain.LessonAggregate{},
				}
			}
			if lessonId.Valid {
				if _, exists := chapterMap[chapterID.UUID]; exists {

					lessonAgg := domain.LessonAggregate{
						Lessons: domain.Lessons{
							ID:          lessonId.UUID,
							LessonType:  lessonType.String,
							Order:       int(lessonOrder.Int16),
							IsCompleted: is_completed,
						},
					}

					if videoID.Valid {
						lessonAgg.Video = &domain.Video{
							Id:       videoID.UUID,
							Title:    videoTitle.String,
							VideoUrl: videoUrl.String,
						}

					}
					if pdfID.Valid {
						lessonAgg.Pdf = &domain.Pdf{
							Id:     pdfID.UUID,
							Title:  pdfTitle.String,
							PdfUrl: PdfUrl.String,
						}
					}

					chapterMap[chapterID.UUID].Lessons = append(chapterMap[chapterID.UUID].Lessons, lessonAgg)
				}
			}

		}

	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	if courseDetail == nil {
		return nil, fmt.Errorf("course not found or unauthorized")
	}

	for _, ch := range chapterMap {
		courseDetail.Chapters = append(courseDetail.Chapters, *ch)
	}

	return courseDetail, nil
}

func (cr *CourseRepository) GetChapterCount(ctx context.Context, course_id uuid.UUID) (int, error) {

	query, args, err := sq.
		Select("count(*)").
		From("chapters as ch").
		Where(sq.Eq{"course_id": course_id}).
		Where(sq.Eq{"status": "published"}).
		Where("ch.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, fmt.Errorf("failed to build query: %w", err)
	}

	var count int
	err = cr.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to execute query: %w", err)
	}

	// Return the count
	return count, nil
}

func (cr *CourseRepository) GetOneCourse(ctx context.Context, courseID uuid.UUID) (*domain.CourseList, error) {
	var rating, price sql.NullString

	query, args, err := sq.
		Select(
			`c.id`,
			`c.title`,
			`c.price`,
			`c.cover_image`,
			`r.rating`,
			`CONCAT(p.firstname, ' ', p.lastname) AS full_name`,
			`CC.NAME`,
		).From("courses AS c").
		LeftJoin("Course_Category AS CC ON CC.id = C.category_id").
		LeftJoin("users AS u ON u.id=c.created_by").
		LeftJoin("profile AS p ON p.user_id = u.id").
		LeftJoin("ratings AS r ON r.course_id = c.id").
		Where(sq.Eq{"c.status": "published"}).
		Where(sq.Eq{"c.id": courseID}).
		Where("c.deleted_at is NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, errors.New("error creating the query")
	}

	var CourseList domain.CourseList
	err = cr.DB.QueryRow(ctx, query, args...).Scan(
		&CourseList.ID,
		&CourseList.CourseTitle,
		&price,
		&CourseList.CoverImage,
		&rating,
		&CourseList.Profile,
		&CourseList.Category,
	)
	if err != nil {
		return nil, err
	}
	return &CourseList, nil

}
