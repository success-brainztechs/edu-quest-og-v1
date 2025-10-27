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
	"github.com/lib/pq"

	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type LessonRepository struct {
	DB *postgres.DB
}

func NewLessonRepository(db *postgres.DB) *LessonRepository {
	return &LessonRepository{
		DB: db,
	}
}

func (lr *LessonRepository) CreateLesson(ctx context.Context, lessons *domain.LessonAggregate) (*domain.LessonAggregate, error) {

	if lessons == nil {
		return nil, fmt.Errorf("lesson aggregate is nil")
	}

	// Validate lesson type and associated data
	switch lessons.LessonType {
	case "video":
		if lessons.Video == nil {
			return nil, fmt.Errorf("video data is missing for video lesson")
		}
	case "pdf":
		if lessons.Pdf == nil {
			return nil, fmt.Errorf("pdf data is missing for pdf lesson")
		}
	case "quiz":
		if lessons.Quiz == nil {
			return nil, fmt.Errorf("quiz data is missing for quiz lesson")
		}
	default:
		return nil, fmt.Errorf("invalid lesson type: %s", lessons.LessonType)
	}

	tx, err := lr.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	columns := []string{
		"id", "chapter_id", "lesson_type", "lesson_duration", "created_at", "updated_at", "lesson_order",
	}
	values := []any{
		lessons.ID,
		lessons.ChapterID,
		lessons.LessonType,
		lessons.Duration,
		lessons.CreatedAt,
		lessons.UpdatedAt,
		lessons.Order,
	}

	query, args, err := sq.
		Insert("lessons").
		Columns(columns...).
		Values(values...).
		Suffix("Returning id, chapter_id,lesson_duration ,lesson_type, created_at, updated_at, lesson_order").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = lr.DB.QueryRow(ctx, query, args...).Scan(
		&lessons.ID,
		&lessons.ChapterID,
		&lessons.Duration,
		&lessons.LessonType,
		&lessons.CreatedAt,
		&lessons.UpdatedAt,
		&lessons.Order,
	)
	if err != nil {

		return nil, err
	}
	switch lessons.LessonType {
	case "video":
		if lessons.Video != nil {
			videoQuery, videoArgs, err := sq.
				Insert("videos").
				Columns("id", "video_url", "created_at", "updated_at", "title", "lesson_id", "upload_id").
				Values(
					lessons.Video.Id,
					lessons.Video.VideoUrl,
					lessons.CreatedAt,
					lessons.UpdatedAt,
					lessons.Video.Title,
					lessons.ID,
					lessons.Video.UploadID,
				).
				PlaceholderFormat(sq.Dollar).
				ToSql()
			if err != nil {
				return nil, err
			}

			if _, err := tx.Exec(ctx, videoQuery, videoArgs...); err != nil {

				return nil, err
			}

			uquery, uArgs, err := sq.Update("Lessons").
				Set("video_id", lessons.Video.Id).
				Where(sq.Eq{"id": lessons.ID}).
				PlaceholderFormat(sq.Dollar).
				ToSql()
			if err != nil {
				return nil, err
			}

			if _, err := tx.Exec(ctx, uquery, uArgs...); err != nil {
				return nil, err
			}
		}
	case "pdf":
		if lessons.Pdf != nil {
			pdfQuery, pdfArgs, err := sq.
				Insert("pdf").
				Columns("id", "pdf_url", "created_at", "updated_at", "title", "lesson_id").
				Values(
					lessons.Pdf.Id,
					lessons.Pdf.PdfUrl,
					lessons.CreatedAt,
					lessons.UpdatedAt,
					lessons.Pdf.Title,
					lessons.ID,
				).
				PlaceholderFormat(sq.Dollar).
				ToSql()
			if err != nil {
				return nil, err
			}

			if _, err := tx.Exec(ctx, pdfQuery, pdfArgs...); err != nil {
				return nil, err
			}

			uquery, uArgs, err := sq.Update("Lessons").
				Set("pdf_id", lessons.Pdf.Id).
				Where(sq.Eq{"id": lessons.ID}).
				PlaceholderFormat(sq.Dollar).
				ToSql()
			if err != nil {
				return nil, err
			}

			if _, err := tx.Exec(ctx, uquery, uArgs...); err != nil {
				return nil, err
			}
		}
	case "quiz":
		if lessons.Quiz != nil {
			quizQuery, quizArgs, err := sq.
				Insert("quiz").
				Columns("id", "description", "created_at", "updated_at", "title", "lesson_id").
				Values(
					lessons.Quiz.Id,
					lessons.Quiz.Description,
					lessons.CreatedAt,
					lessons.UpdatedAt,
					lessons.Quiz.Title,
					lessons.ID,
				).Suffix("Returning id").
				PlaceholderFormat(sq.Dollar).
				ToSql()
			if err != nil {
				return nil, err
			}

			err = lr.DB.QueryRow(ctx, quizQuery, quizArgs...).Scan(
				&lessons.QuizID,
			)

			if err != nil {
				fmt.Println("Error Save Lesson:", err)
				return nil, err
			}

			uquery, uArgs, err := sq.Update("Lessons").
				Set("quiz_id", lessons.Quiz.Id).
				Where(sq.Eq{"id": lessons.ID}).
				PlaceholderFormat(sq.Dollar).
				ToSql()
			if err != nil {
				return nil, err
			}

			if _, err := tx.Exec(ctx, uquery, uArgs...); err != nil {
				return nil, err
			}
		}
	default:
		fmt.Println("Unsupported lesson type:", lessons.LessonType)
	}

	return lessons, nil
}
func (lr *LessonRepository) IsLessonTitleExist(ctx context.Context, title string, chapter_id uuid.UUID) (bool, error) {
	query, args, err := sq.
		Select("1").
		From("lessons l").
		LeftJoin("videos v ON l.video_id = v.id").
		LeftJoin("pdf p ON l.pdf_id = p.id").
		LeftJoin("quiz q ON l.quiz_id = q.id").
		Where(sq.And{
			sq.Or{
				sq.Eq{"v.title": title},
				sq.Eq{"p.title": title},
				sq.Eq{"q.title": title},
			},
			sq.Eq{"l.chapter_id": chapter_id},
			sq.Expr("l.deleted_at IS NULL"),
		}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return false, err
	}

	var exists int
	err = lr.DB.QueryRow(ctx, query, args...).Scan(&exists)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (lr *LessonRepository) GetChapterIDByURI(ctx context.Context, chid uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Select("id").
		From("chapters").
		Where(sq.Eq{"id": chid}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return uuid.Nil, err
	}

	var chapter_id uuid.UUID
	err = lr.DB.QueryRow(ctx, query, args...).Scan(&chapter_id)
	return chapter_id, err
}

func (lr *LessonRepository) GetLessonsByID(ctx context.Context, lid uuid.UUID) (*domain.Lessons, error) {
	var deleted_at sql.NullTime
	query, args, err := sq.
		Select("id", "chapter_id", "lesson_type", "lesson_order", "video_id", "pdf_id", "quiz_id", "updated_at", "deleted_at").
		From("lessons").
		Where(sq.Eq{"id": lid}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}
	var lessons domain.Lessons

	err = lr.DB.QueryRow(ctx, query, args...).Scan(
		&lessons.ID,
		&lessons.ChapterID,
		&lessons.LessonType,
		&lessons.Order,
		&lessons.VideoID,
		&lessons.PdfID,
		&lessons.QuizID,
		&lessons.UpdatedAt,
		&deleted_at,
	)

	if err != nil {
		return nil, err
	}

	return &lessons, nil
}

func (lr *LessonRepository) GetVideoByLessonId(ctx context.Context, lessonID uuid.UUID) (*domain.Video, error) {
	var deleted_at sql.NullTime
	var uploadID, videoUrl, assetId, playbackId sql.NullString
	var video domain.Video

	query, args, err := sq.
		Select("id", "video_url", "title", "asset_id", "playback_id", "deleted_at", "upload_id").
		From("videos").
		Where(sq.Eq{"lesson_id": lessonID}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = lr.DB.QueryRow(ctx, query, args...).Scan(
		&video.Id,
		&videoUrl,
		&video.Title,
		&assetId,
		&playbackId,
		&deleted_at,
		&uploadID,
	)
	if videoUrl.Valid {
		video.VideoUrl = videoUrl.String
	}
	if uploadID.Valid {
		video.UploadID = uploadID.String
	}
	if assetId.Valid {
		video.AssetID = assetId.String
	}
	if playbackId.Valid {
		video.PlaybackID = playbackId.String
	}

	if err != nil {
		return nil, err
	}

	return &video, nil
}

func (lr *LessonRepository) GetPdfByLessonId(ctx context.Context, lessonID uuid.UUID) (*domain.Pdf, error) {
	var pdf domain.Pdf
	var deleted_at sql.NullTime

	query, args, err := sq.
		Select("id", "pdf_url", "title", "deleted_at").
		From("pdf").
		Where(sq.Eq{"lesson_id": lessonID}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = lr.DB.QueryRow(ctx, query, args...).Scan(
		&pdf.Id,
		&pdf.PdfUrl,
		&pdf.Title,
		&deleted_at,
	)

	if err != nil {
		return nil, err
	}

	return &pdf, nil
}

func (lr *LessonRepository) GetQuizByLessonId(ctx context.Context, lessonID uuid.UUID) (*domain.Quiz, error) {
	var quiz domain.Quiz
	var deleted_at sql.NullTime

	query, args, err := sq.
		Select("id", "description", "title", "deleted_at").
		From("quiz").
		Where(sq.Eq{"lesson_id": lessonID}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = lr.DB.QueryRow(ctx, query, args...).Scan(
		&quiz.Id,
		&quiz.Description,
		&quiz.Title,
		&deleted_at,
	)

	if err != nil {
		return nil, err
	}

	return &quiz, nil
}

func (lr *LessonRepository) GetTypeByLessonId(ctx context.Context, lss *domain.LessonAggregate) (*domain.LessonAggregate, error) {

	switch lss.LessonType {
	case "pdf":
		query, args, err := sq.
			Select("id", "pdf_url", "title", "lesson_id", "updated_at").
			From("pdf").
			Where(sq.Eq{"id": lss.Pdf.Id}).
			Where("deleted_at IS NULL").
			PlaceholderFormat(sq.Dollar).
			ToSql()

		if err != nil {
			return nil, err
		}

		err = lr.DB.QueryRow(ctx, query, args...).Scan(
			&lss.Pdf.Id,
			&lss.Pdf.PdfUrl,
			&lss.Pdf.Title,
			&lss.Pdf.LessonID,
			&lss.Pdf.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

	case "video":
		query, args, err := sq.
			Select("id", "video_url", "title", "lesson_id", "updated_at").
			From("videos").
			Where(sq.Eq{"id": lss.Video.Id}).
			Where("deleted_at IS NULL").
			PlaceholderFormat(sq.Dollar).
			ToSql()

		if err != nil {
			return nil, err
		}

		err = lr.DB.QueryRow(ctx, query, args...).Scan(
			&lss.Video.Id,
			&lss.Video.VideoUrl,
			&lss.Video.Title,
			&lss.Video.LessonID,
			&lss.Video.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

	case "quiz":
		query, args, err := sq.
			Select("id", "description", "title", "lesson_id", "updated_at").
			From("quiz").
			Where(sq.Eq{"id": lss.Quiz.Id}).
			Where("deleted_at IS NULL").
			PlaceholderFormat(sq.Dollar).
			ToSql()

		if err != nil {
			return nil, err
		}

		err = lr.DB.QueryRow(ctx, query, args...).Scan(
			&lss.Quiz.Id,
			&lss.Quiz.Description,
			&lss.Quiz.Title,
			&lss.Quiz.LessonID,
			&lss.Quiz.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

	}
	return lss, nil

}

func (lr *LessonRepository) UpdateVideo(ctx context.Context, video *domain.Video) (*domain.Video, error) {

	title := nullString(video.Title)

	query, args, err := lr.DB.QueryBuilder.Update("videos").
		Set("title", sq.Expr("COALESCE(?, title)", title)).
		Set("video_url", video.VideoUrl).
		Set("upload_id", video.UploadID).
		Set("asset_id", video.AssetID).
		Set("playback_id", video.PlaybackID).
		Set("duration", video.Duration).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": video.Id}).
		Where("deleted_at IS NULL").
		Suffix("RETURNING id,video_url,title, updated_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	// Execute the query
	err = lr.DB.QueryRow(ctx, query, args...).Scan(
		&video.Id,
		&video.VideoUrl,
		&video.Title,
		&video.UpdatedAt,
	)

	if err != nil {

		return nil, err
	}

	return video, nil
}
func (lr *LessonRepository) UpdateMuxData(ctx context.Context, video *domain.Video) (*domain.Video, error) {

	query, args, err := lr.DB.QueryBuilder.Update("videos").
		Set("asset_id", sq.Expr("COALESCE(?, asset_id)", video.AssetID)).
		Set("playback_id", video.PlaybackID).
		Set("duration", video.Duration).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"upload_id": video.UploadID}).
		Where("deleted_at IS NULL").
		Suffix("RETURNING lesson_id,asset_id,playback_id,duration").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	// Execute the query
	err = lr.DB.QueryRow(ctx, query, args...).Scan(
		&video.LessonID,
		&video.AssetID,
		&video.PlaybackID,
		&video.Duration,
	)

	if err != nil {

		return nil, err
	}

	return video, nil
}
func (lr *LessonRepository) GetCourseIDFromLessonID(ctx context.Context, LessonId uuid.UUID) (uuid.UUID, error) {
	query, args, err := sq.
		Select("c.course_id").
		From("chapters c").
		LeftJoin("lessons l on l.chapter_id= c.id").
		Where(sq.Eq{"l.id": LessonId}).
		Where("c.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, err
	}

	var courseID uuid.UUID
	err = lr.DB.QueryRow(ctx, query, args...).Scan(&courseID)
	if err != nil {
		return uuid.Nil, err
	}

	return courseID, nil
}
func (lr *LessonRepository) UpdateLessonUpdatedAt(ctx context.Context, lessonID uuid.UUID) error {

	query, args, err := lr.DB.QueryBuilder.Update("lessons").
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": lessonID}).
		Where("deleted_at IS NULL").
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query: %w", err)
	}

	_, err = lr.DB.Exec(ctx, query, args...)

	if err != nil {
		return err
	}

	return nil
}

func (lr *LessonRepository) UpdatePdf(ctx context.Context, pdf *domain.Pdf) (*domain.Pdf, error) {

	title := nullString(pdf.Title)
	pdf_url := nullString(pdf.PdfUrl)

	query, args, err := lr.DB.QueryBuilder.Update("pdf").
		Set("title", sq.Expr("COALESCE(?, title)", title)).
		Set("pdf_url", sq.Expr("COALESCE(?, pdf_url)", pdf_url)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": pdf.Id}).
		Where("deleted_at IS NULL").
		Suffix("RETURNING id,pdf_url,title, updated_at").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	row := lr.DB.QueryRow(ctx, query, args...)
	err = row.Scan(
		&pdf.Id,
		&pdf.PdfUrl,
		&pdf.Title,
		&pdf.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return pdf, nil
}

func (lr *LessonRepository) UpdateOldLessonOrder(ctx context.Context, order int, lessonId uuid.UUID) error {
	query, args, err := lr.DB.QueryBuilder.Update("lessons").
		Set("lesson_order", sq.Expr("COALESCE(?, lesson_order)", order)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": lessonId}).
		Where("deleted_at IS NULL").
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query: %w", err)
	}

	_, err = lr.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute SQL query: %w", err)
	}

	return nil
}

func (lr *LessonRepository) UpdateLessonDuration(ctx context.Context, duration string, lessonId uuid.UUID) error {
	query, args, err := lr.DB.QueryBuilder.Update("lessons").
		Set("lesson_duration", sq.Expr("COALESCE(?, lesson_duration)", duration)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": lessonId}).
		Where("deleted_at IS NULL").
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build SQL query: %w", err)
	}

	_, err = lr.DB.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to execute SQL query: %w", err)
	}

	return nil
}

func (lr *LessonRepository) UpdateQuiz(ctx context.Context, quiz *domain.UpdateQuizAggregate) (*domain.UpdateQuizAggregate, error) {

	title := nullString(quiz.Title)
	quiz_description := nullString(quiz.Description)
	time_limit := nullString(quiz.TimeLimit)
	passing_score := nullFloat64(quiz.PassingScore)

	query, args, err := lr.DB.QueryBuilder.Update("quiz").
		Set("title", sq.Expr("COALESCE(?, title)", title)).
		Set("description", sq.Expr("COALESCE(?, description)", quiz_description)).
		Set("time_limit", sq.Expr("COALESCE(?, time_limit)", time_limit)).
		Set("passing_score", sq.Expr("COALESCE(?, passing_score)", passing_score)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": quiz.Id}).
		Where("deleted_at IS NULL").
		Suffix("RETURNING id,description,title,time_limit,passing_score").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	// Execute the query
	row := lr.DB.QueryRow(ctx, query, args...)
	if err := row.Scan(
		&quiz.Id,
		&quiz.Description,
		&quiz.Title,
		&quiz.TimeLimit,
		&quiz.PassingScore,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("lesson not found; update failed")
		}

		if lr.DB.ErrorCode(err) == "23505" {
			return nil, errors.New("conflict with existing unique data")
		}

		return nil, fmt.Errorf("database execution error: %w", err)
	}

	return quiz, nil
}

func (lr *LessonRepository) CreateQuestion(ctx context.Context, question *domain.UpdateQuestionAggregate, quizId uuid.UUID) (*domain.UpdateQuestionAggregate, error) {

	if question == nil {
		return nil, fmt.Errorf("quiz aggregate is nil")
	}

	columns := []string{
		"title", "type", "explanation", "quiz_id",
	}
	values := []any{
		question.Title,
		question.Type,
		question.Explanation,
		quizId,
	}

	query, args, err := sq.
		Insert("question").
		Columns(columns...).
		Values(values...).
		Suffix("Returning id, title, type, explanation, quiz_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = lr.DB.QueryRow(ctx, query, args...).Scan(
		&question.Id,
		&question.Title,
		&question.Type,
		&question.Explanation,
		&quizId,
	)

	if err != nil {
		return nil, err
	}

	for i := range question.Answers {
		// Use the reference of the answer in the slice
		currentAnswer := &question.Answers[i]

		columns := []string{
			"answer", "is_correct", "question_id",
		}

		values := []any{
			currentAnswer.Answer,
			currentAnswer.IsCorrect,
			question.Id,
		}

		query, args, err := sq.
			Insert("answer").
			Columns(columns...).
			Values(values...).
			Suffix("Returning id, answer, is_correct, question_id").
			PlaceholderFormat(sq.Dollar).
			ToSql()

		if err != nil {
			fmt.Println("Error Save Answer:", err)
			return nil, err
		}

		err = lr.DB.QueryRow(ctx, query, args...).Scan(
			&currentAnswer.Id,
			&currentAnswer.Answer,
			&currentAnswer.IsCorrect,
			&question.Id,
		)

		if err != nil {
			fmt.Println("Error Save Answer:", err)
			return nil, err
		}
	}

	// fmt.Println(question)
	return question, nil

}

func (lr *LessonRepository) UpdateQuestion(ctx context.Context, question *domain.UpdateQuestionAggregate, quizId uuid.UUID) (*domain.UpdateQuestionAggregate, error) {
	if question == nil {
		return nil, fmt.Errorf("question aggregate is nil")
	}

	query, args, err := sq.
		Update("question").
		Set("title", sq.Expr("COALESCE(?, title)", question.Title)).
		Set("type", sq.Expr("COALESCE(?, type)", question.Type)).
		Set("explanation", sq.Expr("COALESCE(?, explanation)", question.Explanation)).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": question.Id}).
		Where("deleted_at IS NULL").
		Suffix("Returning id, title, type, explanation, quiz_id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		fmt.Println("Error update Question Query building:", err)
		return nil, err
	}

	err = lr.DB.QueryRow(ctx, query, args...).Scan(
		&question.Id,
		&question.Title,
		&question.Type,
		&question.Explanation,
		&quizId,
	)

	if err != nil {
		return nil, err
	}

	for i := range question.Answers {
		// Use the reference of the answer in the slice
		currentAnswer := &question.Answers[i]

		//This means to check if we are updating or adding answer
		if currentAnswer.Id == uuid.Nil {
			columns := []string{
				"answer", "is_correct", "question_id",
			}

			values := []any{
				currentAnswer.Answer,
				currentAnswer.IsCorrect,
				question.Id,
			}

			query, args, err := sq.
				Insert("answer").
				Columns(columns...).
				Values(values...).
				Suffix("Returning id, answer, is_correct, question_id").
				PlaceholderFormat(sq.Dollar).
				ToSql()

			if err != nil {
				return nil, err
			}

			err = lr.DB.QueryRow(ctx, query, args...).Scan(
				&currentAnswer.Id,
				&currentAnswer.Answer,
				&currentAnswer.IsCorrect,
				&question.Id,
			)

			if err != nil {
				return nil, err
			}
		} else {
			// Update the answer fields
			query, args, err := sq.
				Update("answer").
				Set("answer", sq.Expr("COALESCE(?, answer)", currentAnswer.Answer)).
				Set("is_correct", sq.Expr("COALESCE(?, is_correct)", currentAnswer.IsCorrect)).
				Set("updated_at", sq.Expr("NOW()")).
				Where(sq.Eq{"id": currentAnswer.Id}).
				Where("deleted_at IS NULL").
				Suffix("Returning id, answer, is_correct").
				PlaceholderFormat(sq.Dollar).
				ToSql()

			if err != nil {
				return nil, err
			}

			err = lr.DB.QueryRow(ctx, query, args...).Scan(
				&currentAnswer.Id,
				&currentAnswer.Answer,
				&currentAnswer.IsCorrect,
			)

			if err != nil {
				return nil, err
			}
		}

	}

	// fmt.Println(question)
	return question, nil
}

func (lr *LessonRepository) DeleteAnswerByIds(ctx context.Context, ids []uuid.UUID) error {
	query, args, err := sq.
		Update("answer").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": ids}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = lr.DB.Exec(ctx, query, args...)

	return err
}

func (lr *LessonRepository) DeleteAnswersByQuestionId(ctx context.Context, ques_ids []uuid.UUID) error {
	query, args, err := sq.
		Update("answer").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"question_id": ques_ids}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}
	_, err = lr.DB.Exec(ctx, query, args...)

	return err
}

func (lr *LessonRepository) DeleteQuestionByIds(ctx context.Context, ids []uuid.UUID) error {
	query, args, err := sq.
		Update("question").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": ids}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = lr.DB.Exec(ctx, query, args...)
	if err != nil {
		return err
	}

	err = lr.DeleteAnswersByQuestionId(ctx, ids)

	if err != nil {
		return err
	}

	return err
}

func (lr *LessonRepository) GetLessonCountByChapterId(ctx context.Context, chapterID uuid.UUID) (int, error) {

	query, args, err := sq.
		Select("count(*)").
		From("lessons as l").
		Join("chapters As ch on ch.Id=l.chapter_id").
		Join("courses As c on c.ID=ch.course_id").
		Where(sq.Eq{"ch.id": chapterID}).
		Where("l.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, fmt.Errorf("failed to build query: %w", err)
	}

	var count int
	err = lr.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to execute query: %w", err)
	}

	// Return the count
	return count, nil
}
func (lr *LessonRepository) UpdateLessonPreview(ctx context.Context, status bool, lessonID uuid.UUID) error {

	query, args, err := sq.
		Update("lessons").
		Set("preview", status).
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": lessonID}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}
	_, execErr := lr.DB.Exec(ctx, query, args...)
	if execErr != nil {
		return execErr
	}
	return nil

}

func (lr *LessonRepository) UpdateChapterStatusToPublish(ctx context.Context, chapter_id uuid.UUID) error {

	query, args, err := sq.
		Update("chapters").
		Set("status", "published").
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": chapter_id}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}
	_, execErr := lr.DB.Exec(ctx, query, args...)
	if execErr != nil {
		return execErr
	}
	return nil

}
func (lr *LessonRepository) UpdateChapterStatusToDraft(ctx context.Context, chapter_id uuid.UUID) error {

	query, args, err := sq.
		Update("chapters").
		Set("status", "draft").
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": chapter_id}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}
	_, execErr := lr.DB.Exec(ctx, query, args...)
	if execErr != nil {
		return execErr
	}
	return nil

}

func (lr *LessonRepository) DeleteLessonByID(ctx context.Context, lessonID uuid.UUID) error {

	query, args, err := sq.
		Update("lessons").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": lessonID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}
	_, err = lr.DB.Exec(ctx, query, args...)

	return err

}
func (lr *LessonRepository) DeleteVideoByID(ctx context.Context, videoID uuid.UUID) error {
	query, args, err := sq.
		Update("videos").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": videoID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}
	_, err = lr.DB.Exec(ctx, query, args...)

	return err

}

func (lr *LessonRepository) DeletePdfByID(ctx context.Context, pdfID uuid.UUID) error {
	query, args, err := sq.
		Update("pdf").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": pdfID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}
	_, err = lr.DB.Exec(ctx, query, args...)

	return err

}

func (lr *LessonRepository) DeleteQuizById(ctx context.Context, quizID uuid.UUID) error {
	query, args, err := sq.
		Update("quiz").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": quizID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}
	_, err = lr.DB.Exec(ctx, query, args...)

	if err != nil {
		return err
	}

	nquery, args, err := sq.
		Update("question").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"quiz_id": quizID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = lr.DB.Exec(ctx, nquery, args...)

	if err != nil {
		return err
	}

	pquery, args, err := sq.
		Update("answer").
		Set("deleted_at", time.Now()).
		Where("question_id IN (SELECT id FROM question WHERE quiz_id = ?)", quizID).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = lr.DB.Exec(ctx, pquery, args...)

	if err != nil {
		return err
	}

	return err

}

func (lr *LessonRepository) GetLessonCountByCourseID(ctx context.Context, courseID uuid.UUID) (int, error) {
	var count int

	query, args, err := sq.
		Select("COUNT(l.id)").
		From("lessons l").
		Join("chapters ch ON ch.id = l.chapter_id").
		Join("courses c ON c.id = ch.course_id").
		Where(sq.Eq{"c.id": courseID}).
		Where("l.deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, err
	}

	err = lr.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (lr *LessonRepository) LessonCountByChapterID(ctx context.Context, chapterID uuid.UUID) (int, error) {
	query, args, err := sq.
		Select("COUNT(L.ID)").
		From("LESSONS L").
		Join("CHAPTERS CH ON CH.ID = L.CHAPTER_ID").
		Where(sq.Eq{"CH.ID": chapterID}).
		Where("CH.DELETED_AT IS NULL").
		Where("L.DELETED_AT IS NULL").
		Where(sq.Eq{"CH.STATUS": "published"}).
		GroupBy("CH.ID").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return 0, fmt.Errorf("failed to build query: %w", err)
	}

	var count int
	err = lr.DB.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil // If no rows, return count as 0
		}
		return 0, fmt.Errorf("failed to execute query: %w", err)
	}

	return count, nil
}

func (lr *LessonRepository) GetChapterIDFromLessonID(ctx context.Context, lessonID uuid.UUID) (uuid.UUID, error) {

	query, args, err := sq.
		Select("chapter_id").
		From("LESSONS L").
		Where(sq.Eq{"l.ID": lessonID}).
		Where("l.DELETED_AT IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to build query: %w", err)
	}

	var chapter_id uuid.UUID
	err = lr.DB.QueryRow(ctx, query, args...).Scan(&chapter_id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return uuid.Nil, nil
		}
		return uuid.Nil, fmt.Errorf("failed to execute query: %w", err)
	}

	return chapter_id, nil
}

func (lr *LessonRepository) UpdateLessonOrder(ctx context.Context, lessonIDs []uuid.UUID) error {
	query := `
	WITH input_data(id, ord) AS (
		SELECT * FROM unnest($1::uuid[]) WITH ORDINALITY
	)
	UPDATE lessons SET 
		lesson_order = input_data.ord
	FROM input_data 
	WHERE lessons.id = input_data.id;
`

	_, err := lr.DB.Exec(ctx, query, pq.Array(lessonIDs))
	if err != nil {
		return fmt.Errorf("failed to update lesson order: %w", err)
	}
	return nil
}

// func (lr *LessonRepository) UpdateLessonDuration(ctx context.Context, duration string, lessonId uuid.UUID) error {
// 	query, args, err := sq.
// 		Update("lessons").
// 		Set("lesson_duration", duration).
// 		Where(sq.Eq{"id": lessonId}).
// 		PlaceholderFormat(sq.Dollar).
// 		ToSql()
// 	if err != nil {
// 		return err
// 	}
// 	_, err = lr.DB.Exec(ctx, query, args...)
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }
