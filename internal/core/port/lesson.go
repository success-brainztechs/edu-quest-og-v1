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
	UpdateQuiz(ctx context.Context, quiz *domain.QuizAggregate) (*domain.QuizAggregate, error)
	//UpdateQuiz(ctx context.Context, quiz *domain.Quiz) (*domain.QuizAggregate, error)
	//UpdateQuiz(ctx context.Context, quiz *domain.Quiz) (*domain.Quiz, error)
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
}

type LessonService interface {
	Newlesson(ctx context.Context, lss *domain.LessonAggregate) (*domain.LessonAggregate, error)
	UpdateLesson(ctx context.Context, lss *domain.LessonAggregate) (*domain.LessonAggregate, error)
	DeleteLesson(ctx context.Context, lesson *domain.Lessons) error
	GetLessonCountByCourseID(ctx context.Context, courseID uuid.UUID) (int, error)
	GetLessonCountByChapterId(ctx context.Context, chapterID uuid.UUID) (int, error)
	GetChapterIDFromLessonID(ctx context.Context, lessonId uuid.UUID) (uuid.UUID, error)
	UpdateLessonPreview(ctx context.Context, status bool, lessonID uuid.UUID) error
	UpdateLessonOrder(ctx context.Context, lessonIDs []uuid.UUID) error
}
