package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type QuizRepository struct {
	DB *postgres.DB
}

func NewQuizRepository(db *postgres.DB) *QuizRepository {
	return &QuizRepository{
		DB: db,
	}
}

func (qr *QuizRepository) CreateQuestion(ctx context.Context, question *domain.QuestionAggregate) (*domain.QuestionAggregate, error) {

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
		question.QuizId,
	}

	query, args, err := sq.
		Insert("question").
		Columns(columns...).
		Values(values...).
		Suffix("Returning id, title, type, explanation, quiz_id, created_at, updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		fmt.Println("Error Save Question:", err)
		return nil, err
	}

	err = qr.DB.QueryRow(ctx, query, args...).Scan(
		&question.Id,
		&question.Title,
		&question.Type,
		&question.Explanation,
		&question.QuizId,
		&question.CreatedAt,
		&question.UpdatedAt,
	)

	if err != nil {
		fmt.Println("Error Save Question:", err)
		return nil, err
	}

	for i := range question.Answers {
		// Use the reference of the answer in the slice
		currentAnswer := &question.Answers[i]

		currentAnswer.QuestionId = question.Id

		columns := []string{
			"answer", "is_correct", "question_id",
		}

		values := []any{
			currentAnswer.Answer,
			currentAnswer.IsCorrect,
			currentAnswer.QuestionId,
		}

		query, args, err := sq.
			Insert("answer").
			Columns(columns...).
			Values(values...).
			Suffix("Returning id, answer, is_correct, question_id, created_at, updated_at").
			PlaceholderFormat(sq.Dollar).
			ToSql()

		if err != nil {
			fmt.Println("Error Save Answer:", err)
			return nil, err
		}

		err = qr.DB.QueryRow(ctx, query, args...).Scan(
			&currentAnswer.Id,
			&currentAnswer.Answer,
			&currentAnswer.IsCorrect,
			&currentAnswer.QuestionId,
			&currentAnswer.CreatedAt,
			&currentAnswer.UpdatedAt,
		)

		if err != nil {
			fmt.Println("Error Save Answer:", err)
			return nil, err
		}
	}

	// fmt.Println(question)
	return question, nil

}

func (qr *QuizRepository) GetQuestionById(ctx context.Context, Id uuid.UUID) (*domain.Question, error) {

	var question domain.Question

	query, args, err := sq.
		Select("id", "title", "type", "explanation", "quiz_id", "created_at", "updated_at", "deleted_at").
		From("question").
		Where(sq.Eq{"id": Id}).
		Where("deleted_at IS NULL").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	err = qr.DB.QueryRow(ctx, query, args...).Scan(
		&question.Id,
		&question.Title,
		&question.Type,
		&question.Explanation,
		&question.QuizId,
		&question.CreatedAt,
		&question.UpdatedAt,
		&question.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &question, nil
}

func (qr *QuizRepository) UpdateQuestion(ctx context.Context, question *domain.QuestionAggregate) (*domain.QuestionAggregate, error) {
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
		Suffix("Returning id, title, type, explanation, quiz_id, created_at, updated_at").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		fmt.Println("Error update Question Query building:", err)
		return nil, err
	}

	err = qr.DB.QueryRow(ctx, query, args...).Scan(
		&question.Id,
		&question.Title,
		&question.Type,
		&question.Explanation,
		&question.QuizId,
		&question.CreatedAt,
		&question.UpdatedAt,
	)

	if err != nil {
		fmt.Println("Error update Question Execution:", err)
		return nil, err
	}

	for i := range question.Answers {
		// Use the reference of the answer in the slice
		currentAnswer := &question.Answers[i]

		// Update the answer fields
		query, args, err := sq.
			Update("answer").
			Set("answer", sq.Expr("COALESCE(?, answer)", currentAnswer.Answer)).
			Set("is_correct", sq.Expr("COALESCE(?, is_correct)", currentAnswer.IsCorrect)).
			Set("updated_at", sq.Expr("NOW()")).
			Where(sq.Eq{"id": currentAnswer.Id}).
			Where("deleted_at IS NULL").
			Suffix("Returning id, answer, is_correct, question_id, created_at, updated_at").
			PlaceholderFormat(sq.Dollar).
			ToSql()

		if err != nil {
			fmt.Println("Error update answer:", err)
			return nil, err
		}

		err = qr.DB.QueryRow(ctx, query, args...).Scan(
			&currentAnswer.Id,
			&currentAnswer.Answer,
			&currentAnswer.IsCorrect,
			&currentAnswer.QuestionId,
			&currentAnswer.CreatedAt,
			&currentAnswer.UpdatedAt,
		)

		if err != nil {
			fmt.Println("Error update answer:", err)
			return nil, err
		}
	}

	// fmt.Println(question)
	return question, nil
}

func (qr *QuizRepository) AddAnswersToQuestion(ctx context.Context, answers []domain.Answer, question_id uuid.UUID) ([]domain.Answer, error) {

	for i := range answers {
		// Use the reference of the answer in the slice
		currentAnswer := &answers[i]
		currentAnswer.QuestionId = question_id

		columns := []string{
			"answer", "is_correct", "question_id",
		}

		values := []any{
			currentAnswer.Answer,
			currentAnswer.IsCorrect,
			question_id,
		}

		query, args, err := sq.
			Insert("answer").
			Columns(columns...).
			Values(values...).
			Suffix("Returning id, answer, is_correct, question_id, created_at, updated_at").
			PlaceholderFormat(sq.Dollar).
			ToSql()

		if err != nil {
			fmt.Println("Error Save Answer:", err)
			return nil, err
		}

		err = qr.DB.QueryRow(ctx, query, args...).Scan(
			&currentAnswer.Id,
			&currentAnswer.Answer,
			&currentAnswer.IsCorrect,
			&currentAnswer.QuestionId,
			&currentAnswer.CreatedAt,
			&currentAnswer.UpdatedAt,
		)

		if err != nil {
			fmt.Println("Error Save Answer:", err)
			return nil, err
		}
	}

	return answers, nil
}

func (qr *QuizRepository) DeleteAnswerByIds(ctx context.Context, ids []uuid.UUID) error {
	query, args, err := sq.
		Update("answer").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": ids}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	_, err = qr.DB.Exec(ctx, query, args...)

	return err
}

func (qr *QuizRepository) DeleteAnswersByQuestionId(ctx context.Context, ques_id uuid.UUID) error {
	query, args, err := sq.
		Update("answer").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"question_id": ques_id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}
	_, err = qr.DB.Exec(ctx, query, args...)

	return err
}

func (qr *QuizRepository) DeleteQuestionById(ctx context.Context, id uuid.UUID) error {
	query, args, err := sq.
		Update("question").
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return err
	}

	err = qr.DeleteAnswersByQuestionId(ctx, id)

	if err != nil {
		return err
	}
	_, err = qr.DB.Exec(ctx, query, args...)

	return err
}

func (qr *QuizRepository) InsertSubmittedAnswers(ctx context.Context, studentId uuid.UUID, quizId uuid.UUID, QuestionAnswers domain.QuestionAnswerIds, sessionId uuid.UUID) ([]domain.StudentAnswers, error) {
	var singleStudentAns domain.StudentAnswers
	var totalStudentAns []domain.StudentAnswers

	for _, ansId := range QuestionAnswers.AnswerIds {

		columns := []string{
			"student_id", "quiz_id", "question_id", "answer_id", "session_id",
		}

		values := []any{
			studentId,
			quizId,
			QuestionAnswers.QuestionId,
			ansId,
			sessionId,
		}

		query, args, err := sq.
			Insert("student_answers").
			Columns(columns...).
			Values(values...).
			Suffix("Returning id, student_id, quiz_id, question_id, answer_id, created_at, updated_at").
			PlaceholderFormat(sq.Dollar).
			ToSql()

		if err != nil {
			fmt.Println("Error Save Answer:", err)
			return nil, err
		}

		err = qr.DB.QueryRow(ctx, query, args...).Scan(
			&singleStudentAns.Id,
			&singleStudentAns.StudentId,
			&singleStudentAns.QuizId,
			&singleStudentAns.QuestionId,
			&singleStudentAns.AnswerId,
			&singleStudentAns.CreatedAt,
			&singleStudentAns.UpdatedAt,
		)

		if err != nil {
			fmt.Println("Error Save Answer:", err)
			return nil, err
		}

		totalStudentAns = append(totalStudentAns, singleStudentAns)
	}

	return totalStudentAns, nil
}

func (qr *QuizRepository) CreateQuizSession(ctx context.Context, studentId uuid.UUID, quizId uuid.UUID) (uuid.UUID, error) {
	var sessionId uuid.UUID

	columns := []string{
		"student_id", "quiz_id",
	}

	values := []any{
		studentId,
		quizId,
	}

	query, args, err := sq.
		Insert("quiz_sessions").
		Columns(columns...).
		Values(values...).
		Suffix("Returning id").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		fmt.Println("Error creating query for quiz session:", err)
		return uuid.Nil, err
	}

	err = qr.DB.QueryRow(ctx, query, args...).Scan(
		&sessionId,
	)

	if err != nil {
		fmt.Println("Error creating quiz session:", err)
		return uuid.Nil, err
	}

	return sessionId, nil
}

func (qr *QuizRepository) GetQuizDetailsByLessonID(ctx context.Context, lessonID uuid.UUID) (*domain.QuizAggregate, error) {

	args := []interface{}{
		lessonID,
	}

	query := `
	 SELECT
        Q.LESSON_ID,
        Q.ID AS QUIZ_ID,
        Q.TITLE AS QUIZ_TITLE,
        Q.DESCRIPTION AS QUIZ_DESCRIPTION,
        JSON_AGG(
            JSON_BUILD_OBJECT(
                'id', QUES.ID,
                'title', QUES.TITLE,
                'type', QUES.TYPE,
                'explanation', QUES.EXPLANATION,
                'answers', (
                    SELECT JSON_AGG(
                        JSON_BUILD_OBJECT(
                            'id', A.ID,
                            'answer', A.ANSWER,
                            'is_correct', A.IS_CORRECT
                        )
                    )
                    FROM ANSWER A
                    WHERE A.QUESTION_ID = QUES.ID AND A.DELETED_AT IS NULL
                )
            )
        ) FILTER (WHERE QUES.ID IS NOT NULL) AS QUESTIONS
    FROM
        QUIZ Q
        LEFT JOIN QUESTION QUES ON QUES.QUIZ_ID = Q.ID AND QUES.DELETED_AT IS NULL
    WHERE
        Q.LESSON_ID = $1 AND Q.DELETED_AT IS NULL
    GROUP BY
        Q.LESSON_ID, Q.ID, Q.TITLE, Q.DESCRIPTION
	`

	var (
		lessonIDStr     uuid.UUID
		quizId          uuid.UUID
		quizTitle       string
		quizDescription string
		questionJson    []byte
	)
	err := qr.DB.QueryRow(ctx, query, args...).Scan(
		&lessonIDStr,
		&quizId,
		&quizTitle,
		&quizDescription,
		&questionJson,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	var question []domain.QuestionAggregate
	if len(questionJson) > 0 {
		if err := json.Unmarshal(questionJson, &question); err != nil {
			return nil, fmt.Errorf("failed to unmarshal questions:%w", err)
		}
	}
	quiz := domain.Quiz{
		Id:          quizId,
		LessonID:    lessonIDStr,
		Title:       quizTitle,
		Description: quizDescription,
	}
	return &domain.QuizAggregate{
		Quiz:      quiz,
		Questions: question,
	}, nil

}

func (qr *QuizRepository) QuizScoring(ctx context.Context, studentId uuid.UUID, quizId uuid.UUID, sessionId uuid.UUID) (*domain.QuizEvaluation, error) {
	args := []interface{}{
		studentId,
		quizId,
		sessionId,
	}

	query := `WITH
		-- 1. Student's submitted answers for the quiz
		submitted AS (
		SELECT sa.question_id, sa.answer_id
		FROM student_answers sa
		WHERE sa.student_id = $1
			AND sa.quiz_id = $2
			AND sa.session_id = $3
		),

		-- 2. Correct answers from answer table
		correct_answers AS (
		SELECT a.question_id, a.id AS answer_id
		FROM answer a
		WHERE a.is_correct = TRUE
		),

		-- 3. Question info (type, weight, explanation)
		question_info AS (
		SELECT q.id AS question_id, q.type, q.weight, q.explanation
		FROM question q
		WHERE q.quiz_id = $2
		),

		-- 4. Aggregate correct and submitted answers per question
		evaluated AS (
		SELECT
			qi.question_id,
			qi.explanation,
			qi.type,
			qi.weight,
			ARRAY(
			SELECT ca.answer_id
			FROM correct_answers ca
			WHERE ca.question_id = qi.question_id
			) AS correct_ans,
			ARRAY(
			SELECT s.answer_id
			FROM submitted s
			WHERE s.question_id = qi.question_id
			) AS submitted_ans
		FROM question_info qi
		WHERE qi.question_id IN (SELECT question_id FROM submitted)
		),

		-- 5. Determine score per question
		scored AS (
		SELECT
			e.question_id,
			e.explanation,
			e.correct_ans,
			e.submitted_ans,
			e.weight,
			CASE
			WHEN e.type = 'single'
				AND cardinality(e.correct_ans) = 1
				AND cardinality(e.submitted_ans) = 1
				AND e.correct_ans[1] = e.submitted_ans[1] THEN e.weight

			WHEN e.type = 'multiple'
				AND ARRAY(SELECT unnest(e.correct_ans) ORDER BY 1)
					= ARRAY(SELECT unnest(e.submitted_ans) ORDER BY 1) THEN e.weight

			ELSE 0
			END AS earned_score
		FROM evaluated e
		)

		-- 6. Final JSON output
		SELECT json_build_object(
		'total_score', SUM(earned_score),
		'evaluation', json_agg(
			json_build_object(
			'question_id', question_id,
			'correct_ans', correct_ans,
			'submitted_ans', submitted_ans,
			'explanation', explanation
			)
		)
		) AS result
		FROM scored;
		`
	var (
		resultJson []byte
	)
	err := qr.DB.QueryRow(ctx, query, args...).Scan(
		&resultJson,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	var evaluation domain.QuizEvaluation
	if len(resultJson) > 0 {
		if err := json.Unmarshal(resultJson, &evaluation); err != nil {
			return nil, fmt.Errorf("failed to unmarshal questions:%w", err)
		}
	}
	fmt.Println("EVAL-RESULTS", evaluation)

	return &evaluation, nil
}

func (qr *QuizRepository) GetLastQuizSessionId(ctx context.Context, studentId uuid.UUID, quizId uuid.UUID) (uuid.UUID, error) {
	var sessionId uuid.UUID

	query, args, err := sq.
		Select("id").
		From("quiz_sessions").
		Where(sq.Eq{"student_id": studentId}).
		Where(sq.Eq{"quiz_id": quizId}).
		OrderBy("created_at DESC").
		Limit(1).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return uuid.Nil, err
	}

	err = qr.DB.QueryRow(ctx, query, args...).Scan(
		&sessionId,
	)
	if err != nil {
		return uuid.Nil, nil
	}

	return sessionId, nil
}

func (qr *QuizRepository) CreateQuiz(ctx context.Context, quiz *domain.QuizAggregate, chapterId uuid.UUID) (*domain.QuizAggregate, error) {
	if quiz == nil {
		return nil, fmt.Errorf("quiz aggregate is null")
	}

	tx, err := qr.DB.Begin(ctx)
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
		"chapter_id", "lesson_type", "lesson_duration", "lesson_order",
	}
	values := []any{
		chapterId,
		"quiz",
		quiz.Quiz.TimeLimit,
		quiz.Order,
	}

	query, args, err := sq.
		Insert("lessons").
		Columns(columns...).
		Values(values...).
		Suffix("Returning id, lesson_duration, lesson_order").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = qr.DB.QueryRow(ctx, query, args...).Scan(
		&quiz.Quiz.LessonID,
		&quiz.Quiz.TimeLimit,
		&quiz.Order,
	)

	if err != nil {
		return nil, err
	}

	quizQuery, quizArgs, err := sq.
		Insert("quiz").
		Columns("description", "time_limit", "passing_score", "title", "lesson_id").
		Values(
			quiz.Quiz.Description,
			quiz.Quiz.TimeLimit,
			quiz.Quiz.PassingScore,
			quiz.Quiz.Title,
			quiz.Quiz.LessonID,
		).Suffix("Returning id").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	err = qr.DB.QueryRow(ctx, quizQuery, quizArgs...).Scan(
		&quiz.Quiz.Id,
	)

	if err != nil {
		fmt.Println("Error Save Lesson:", err)
		return nil, err
	}

	uquery, uArgs, err := sq.Update("Lessons").
		Set("quiz_id", quiz.Quiz.Id).
		Where(sq.Eq{"id": quiz.Quiz.LessonID}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, uquery, uArgs...); err != nil {
		return nil, err
	}

	for i := range quiz.Questions {
		quiz.Questions[i].QuizId = quiz.Quiz.Id
		createdQuestion, err := qr.CreateQuestion(ctx, &quiz.Questions[i])
		if err != nil {
			return nil, err
		}
		quiz.Questions[i] = *createdQuestion
	}

	return quiz, nil
}
