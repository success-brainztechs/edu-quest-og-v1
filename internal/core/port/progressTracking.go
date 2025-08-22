package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type ProgressTrackingRepository interface {
	InsertIntoUserLessonProgress(ctx context.Context, lessonProgress *domain.UserLessonProgress) (*domain.UserLessonProgress, error)
	GetUserProgressCourseIdFromCourseIdAndUserId(ctx context.Context, courseID, userId uuid.UUID) (uuid.UUID, error)
	//UpdateUserProgressCourseTimeStamp(ctx context.Context, userCourseProgressid uuid.UUID) error
	UpdateUserProgressCourseTimeStamp(ctx context.Context, userCourseProgressid, lessonID uuid.UUID) error
	//InsertIntoUserCourseProgress(ctx context.Context, courseProgress *domain.UserCourseProgress) (*domain.UserCourseProgress, error)
	GetCompletedLessonCountByCourseID(ctx context.Context, userID, courseID uuid.UUID) (int, error)
	UpdateCourseProgressPercent(ctx context.Context, ucp *domain.UserCourseProgress) error
	GetCountOfCompletedLessonsByChapterID(ctx context.Context, userID, chapterID uuid.UUID) (int, error)
	//InsertIntoChapterProgress(ctx context.Context, userID, CourseId, chapter_ID uuid.UUID) (uuid.UUID, error)
	InsertIntoChapterProgress(ctx context.Context, progess *domain.UserChapterProgress) (uuid.UUID, error)
	GetCourseIDFromLessonID(ctx context.Context, LessonId uuid.UUID) (uuid.UUID, error)
	UpdateCourseToCompleted(ctx context.Context, ucp *domain.UserCourseProgress) error
	GetCompletedLessonsByCourseAndUser(ctx context.Context, courseID uuid.UUID, userID uuid.UUID) ([]*domain.CompletedLesson, error)
	GetCompletedLessonDurations(ctx context.Context, userID uuid.UUID) ([]*string, error)
	GetCompletedCourseCountByUserId(ctx context.Context, userID uuid.UUID) (int, error)
}

type ProgressTrackingService interface {
	InsertForLessonProgress(ctx context.Context, lessProgress *domain.UserLessonProgress) (*domain.UserLessonProgress, error)
	//InsertIntoUserCourseProgress(ctx context.Context, courseProgress *domain.UserCourseProgress) (*domain.UserCourseProgress, error)
	UpdateUserCourseProgressTimeStamp(ctx context.Context, courseProgress *domain.UserCourseProgress) error
	GetProgressPercentage(ctx context.Context, ucp *domain.UserCourseProgress) (*domain.UserCourseProgress, error)
	IsChapterCompleted(ctx context.Context, ev *domain.Event) (bool, error)
	StudentProfileStats(ctx context.Context, userID uuid.UUID) (*domain.StudentStats, error)
}
