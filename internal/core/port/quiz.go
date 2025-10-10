package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type QuizRepository interface {
	CreateQuestion(ctx context.Context, question *domain.QuestionAggregate) (*domain.QuestionAggregate, error)
	DeleteAnswerByIds(ctx context.Context, ids []uuid.UUID) error
	DeleteAnswersByQuestionId(ctx context.Context, ques_id uuid.UUID) error
	DeleteQuestionById(ctx context.Context, id uuid.UUID) error
	GetQuestionById(ctx context.Context, Id uuid.UUID) (*domain.Question, error)
	UpdateQuestion(ctx context.Context, question *domain.QuestionAggregate) (*domain.QuestionAggregate, error)
	AddAnswersToQuestion(ctx context.Context, answers []domain.Answer, question_id uuid.UUID) ([]domain.Answer, error)
	GetQuizDetailsByLessonID(ctx context.Context, lessonID uuid.UUID) (*domain.QuizAggregate, error)
	InsertSubmittedAnswers(ctx context.Context, studentId uuid.UUID, quizId uuid.UUID, QuestionAnswers domain.QuestionAnswerIds, sessionId uuid.UUID) ([]domain.StudentAnswers, error)
	GetLastQuizSessionId(ctx context.Context, studentId uuid.UUID, quizId uuid.UUID) (uuid.UUID, error)
	CreateQuizSession(ctx context.Context, studentId uuid.UUID, quizId uuid.UUID) (uuid.UUID, error)
	QuizScoring(ctx context.Context, studentId uuid.UUID, quizId uuid.UUID, sessionId uuid.UUID) (*domain.QuizEvaluation, error)
	CreateQuiz(ctx context.Context, quiz *domain.QuizAggregate, chapterId uuid.UUID) (*domain.QuizAggregate, error)
}

type QuizService interface {
	CreateQuestion(ctx context.Context, ques *domain.QuestionAggregate) (*domain.QuestionAggregate, error)
	UpdateQuestion(ctx context.Context, ques *domain.QuestionAggregate, deleted_ids []uuid.UUID) (*domain.QuestionAggregate, error)
	DeleteQuestionById(ctx context.Context, id uuid.UUID) error
	AddAnswersToQuestion(ctx context.Context, answers []domain.Answer, question_id uuid.UUID) ([]domain.Answer, error)
	GetQuizDetailsByLessonID(ctx context.Context, lessonID uuid.UUID) (*domain.QuizAggregate, error)
	InsertQuizAnswers(ctx context.Context, studentId uuid.UUID, quizId uuid.UUID, QuestionAnswers []domain.QuestionAnswerIds) ([]domain.StudentAnswers, error)
	QuizScoring(ctx context.Context, studentId uuid.UUID, quizId uuid.UUID) (*domain.QuizEvaluation, error)
	CreateQuiz(ctx context.Context, quiz *domain.QuizAggregate, chapterId uuid.UUID) (*domain.QuizAggregate, error)
}
