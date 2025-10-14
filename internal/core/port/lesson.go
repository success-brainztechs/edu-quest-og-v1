package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type LessonRepository interface {
	CreateLesson(ctx context.Context, lessons *domain.LessonAggregate) (*domain.LessonAggregate, error)
	GetChapterIDByURI(ctx context.Context, chid uuid.UUID) (uuid.UUID, error)
	GetLessonsByID(ctx context.Context, lid uuid.UUID) (*domain.Lessons, error)
	GetVideoByLessonId(ctx context.Context, lessonID uuid.UUID) (*domain.Video, error)
	GetPdfByLessonId(ctx context.Context, lessonID uuid.UUID) (*domain.Pdf, error)
	GetQuizByLessonId(ctx context.Context, lessonID uuid.UUID) (*domain.Quiz, error)
	UpdateVideo(ctx context.Context, video *domain.Video) (*domain.Video, error)
	UpdatePdf(ctx context.Context, pdf *domain.Pdf) (*domain.Pdf, error)
	UpdateQuiz(ctx context.Context, quiz *domain.UpdateQuizAggregate) (*domain.UpdateQuizAggregate, error)
	CreateQuestion(ctx context.Context, question *domain.UpdateQuestionAggregate, quizId uuid.UUID) (*domain.UpdateQuestionAggregate, error)
	UpdateQuestion(ctx context.Context, question *domain.UpdateQuestionAggregate, quizId uuid.UUID) (*domain.UpdateQuestionAggregate, error)
	DeleteAnswerByIds(ctx context.Context, ids []uuid.UUID) error
	DeleteQuestionByIds(ctx context.Context, ids []uuid.UUID) error
	DeleteAnswersByQuestionId(ctx context.Context, ques_ids []uuid.UUID) error
	GetLessonCountByChapterId(ctx context.Context, chapterID uuid.UUID) (int, error)
	UpdateChapterStatusToPublish(ctx context.Context, chapter_id uuid.UUID) error
	UpdateChapterStatusToDraft(ctx context.Context, chapter_id uuid.UUID) error
	DeleteLessonByID(ctx context.Context, lesson uuid.UUID) error
	DeletePdfByID(ctx context.Context, pdfID uuid.UUID) error
	DeleteVideoByID(ctx context.Context, videoID uuid.UUID) error
	DeleteQuizById(ctx context.Context, quizID uuid.UUID) error
	GetLessonCountByCourseID(ctx context.Context, courseID uuid.UUID) (int, error)
	LessonCountByChapterID(ctx context.Context, chapterID uuid.UUID) (int, error)
	IsLessonTitleExist(ctx context.Context, title string, chapter_id uuid.UUID) (bool, error)
	UpdateLessonPreview(ctx context.Context, status bool, lessonID uuid.UUID) error
	GetChapterIDFromLessonID(ctx context.Context, lesson_id uuid.UUID) (uuid.UUID, error)
	UpdateLessonOrder(ctx context.Context, lessonIDs []uuid.UUID) error
	UpdateMuxData(ctx context.Context, video *domain.Video) (*domain.Video, error)
	GetCourseIDFromLessonID(ctx context.Context, LessonId uuid.UUID) (uuid.UUID, error)
	UpdateLessonDuration(ctx context.Context, duration string, lessonID uuid.UUID) error
	UpdateOldLessonOrder(ctx context.Context, order int, lessonId uuid.UUID) error
	UpdateLessonUpdatedAt(ctx context.Context, lessonID uuid.UUID) error
}

type LessonService interface {
	Newlesson(ctx context.Context, lss *domain.LessonAggregate, meta *domain.Meta) (*domain.LessonAggregate, error)
	UpdateLesson(ctx context.Context, lss *domain.UpdateLessonAggregate, meta *domain.Meta) (*domain.UpdateLessonAggregate, error)
	DeleteLesson(ctx context.Context, lesson *domain.Lessons, meta *domain.Meta) error
	GetLessonCountByCourseID(ctx context.Context, courseID uuid.UUID) (int, error)
	GetLessonCountByChapterId(ctx context.Context, chapterID uuid.UUID) (int, error)
	GetChapterIDFromLessonID(ctx context.Context, lessonId uuid.UUID) (uuid.UUID, error)
	UpdateLessonPreview(ctx context.Context, status bool, lessonID uuid.UUID) error
	UpdateLessonOrder(ctx context.Context, lessonIDs []uuid.UUID) error
	UpdateMuxData(ctx context.Context, video *domain.Video) (*domain.Video, error)
	GetCourseIDFromLessonID(ctx context.Context, LessonId uuid.UUID) (uuid.UUID, error)
	UpdateLessonDuration(ctx context.Context, duration string, lessonID uuid.UUID) error
}
