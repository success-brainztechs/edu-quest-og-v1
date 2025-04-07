package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type ProgressTrackingRepository interface {
	InsertIntoUserLessonProgress(ctx context.Context, lessonProgress *domain.User_Lesson_Progress) (*domain.User_Lesson_Progress, error)
	GetUserProgressCourseIdFromCourseIdAndUserId(ctx context.Context, courseID, userId uuid.UUID) (uuid.UUID, error)
	//UpdateUserProgressCourseTimeStamp(ctx context.Context, userCourseProgressid uuid.UUID) error
	UpdateUserProgressCourseTimeStamp(ctx context.Context, userCourseProgressid, lessonID uuid.UUID) error
	//InsertIntoUserCourseProgress(ctx context.Context, courseProgress *domain.User_Course_Progress) (*domain.User_Course_Progress, error)
	GetCompletedLessonCountByCourseID(ctx context.Context, userID, courseID uuid.UUID) (int, error)
	UpdateCourseProgressPercent(ctx context.Context, ucp *domain.User_Course_Progress) error
	GetCountOfCompletedLessonsByChapterID(ctx context.Context, userID, chapterID uuid.UUID) (int, error)
	//InsertIntoChapterProgress(ctx context.Context, userID, CourseId, chapter_ID uuid.UUID) (uuid.UUID, error)
	InsertIntoChapterProgress(ctx context.Context, progess *domain.User_Chapter_Progress) (uuid.UUID, error)
	GetCourseIDFromLessonID(ctx context.Context, LessonId uuid.UUID) (uuid.UUID, error)
	UpdateCourseToCompleted(ctx context.Context, ucp *domain.User_Course_Progress) error
}

type ProgressTrackingService interface {
	InsertForLessonProgress(ctx context.Context, lessProgress *domain.User_Lesson_Progress) (*domain.User_Lesson_Progress, error)
	//InsertIntoUserCourseProgress(ctx context.Context, courseProgress *domain.User_Course_Progress) (*domain.User_Course_Progress, error)
	UpdateUserCourseProgressTimeStamp(ctx context.Context, courseProgress *domain.User_Course_Progress) error
	GetProgressPercentage(ctx context.Context, ucp *domain.User_Course_Progress) (*domain.User_Course_Progress, error)
	IsChapterCompleted(ctx context.Context, ev *domain.Event) (bool, error)
}
