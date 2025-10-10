package service

import (
	"context"
	"errors"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type QuizService struct {
	Repo       port.QuizRepository
	LessonRepo port.LessonRepository
}

func NewQuizService(repo port.QuizRepository, lessonRepo port.LessonRepository) *QuizService {
	return &QuizService{
		Repo:       repo,
		LessonRepo: lessonRepo,
	}
}

func (qs *QuizService) CreateQuiz(ctx context.Context, quiz *domain.QuizAggregate, chapterId uuid.UUID) (*domain.QuizAggregate, error) {
	_, err := qs.LessonRepo.GetChapterIDByURI(ctx, chapterId)

	if err != nil {
		return nil, errors.New("chapterID error")
	}

	exists, err := qs.LessonRepo.IsLessonTitleExist(ctx, quiz.Quiz.Title, chapterId)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrSameLesson
	}

	quiz, err = qs.Repo.CreateQuiz(ctx, quiz, chapterId)
	if err != nil {
		return nil, err
	}

	count, err := qs.LessonRepo.GetLessonCountByChapterId(ctx, chapterId)

	if err != nil {
		return nil, err

	}

	if count > 0 {
		err := qs.LessonRepo.UpdateChapterStatusToPublish(ctx, chapterId)

		if err != nil {
			return nil, err
		}

	}

	return quiz, nil
}

func (qs *QuizService) CreateQuestion(ctx context.Context, ques *domain.QuestionAggregate) (*domain.QuestionAggregate, error) {

	question, err := qs.Repo.CreateQuestion(ctx, ques)

	if err != nil {
		return nil, err
	}

	return question, nil

}

func (qs *QuizService) UpdateQuestion(ctx context.Context, ques *domain.QuestionAggregate, deleted_ids []uuid.UUID) (*domain.QuestionAggregate, error) {

	ques, err := qs.Repo.UpdateQuestion(ctx, ques)

	if err != nil {
		return nil, err
	}

	err = qs.Repo.DeleteAnswerByIds(ctx, deleted_ids)

	if err != nil {
		return nil, err
	}

	return ques, err
}

func (qs *QuizService) AddAnswersToQuestion(ctx context.Context, answers []domain.Answer, question_id uuid.UUID) ([]domain.Answer, error) {
	answers, err := qs.Repo.AddAnswersToQuestion(ctx, answers, question_id)

	if err != nil {
		return nil, err
	}

	return answers, err
}

func (qs *QuizService) DeleteQuestionById(ctx context.Context, id uuid.UUID) error {
	err := qs.Repo.DeleteQuestionById(ctx, id)

	return err
}

func (qs *QuizService) GetQuizDetailsByLessonID(ctx context.Context, lessonID uuid.UUID) (*domain.QuizAggregate, error) {
	return qs.Repo.GetQuizDetailsByLessonID(ctx, lessonID)
}

func (qs *QuizService) InsertQuizAnswers(ctx context.Context, studentId uuid.UUID, quizId uuid.UUID, QuestionAnswers []domain.QuestionAnswerIds) ([]domain.StudentAnswers, error) {

	//first create session and then retrieve session id from there.
	sessionId, err := qs.Repo.CreateQuizSession(ctx, studentId, quizId)
	if err != nil {
		return nil, err
	}

	var InsertedStudentAnswers []domain.StudentAnswers

	for _, QnA := range QuestionAnswers {
		studentAnswers, err := qs.Repo.InsertSubmittedAnswers(ctx, studentId, quizId, QnA, sessionId)

		if err != nil {
			return nil, err
		}

		InsertedStudentAnswers = append(InsertedStudentAnswers, studentAnswers...)
	}

	return InsertedStudentAnswers, nil
}

func (qs *QuizService) QuizScoring(ctx context.Context, studentId uuid.UUID, quizId uuid.UUID) (*domain.QuizEvaluation, error) {

	//First find the latest session.
	sessionId, err := qs.Repo.GetLastQuizSessionId(ctx, studentId, quizId)
	if err != nil {
		return nil, err
	}

	return qs.Repo.QuizScoring(ctx, studentId, quizId, sessionId)
}
