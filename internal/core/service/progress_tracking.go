package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type ProgressTrackingService struct {
	repo          port.ProgressTrackingRepository
	enrollservice port.EnrollmentService
	LessonService port.LessonService
	jobService    port.JobService
	RatingService port.RatingService
	EmailService  port.EmailService
	UserService   port.UserService
}

func NewProgressTrackingService(
	Repo port.ProgressTrackingRepository,
	enrollservice port.EnrollmentService,
	ls port.LessonService,
	js port.JobService,
	rs port.RatingService,
	es port.EmailService,
	us port.UserService,
) *ProgressTrackingService {
	return &ProgressTrackingService{repo: Repo,
		enrollservice: enrollservice,
		LessonService: ls,
		jobService:    js,
		RatingService: rs,
		EmailService:  es,
		UserService:   us}
}

func (lp *ProgressTrackingService) UpdateUserCourseProgressTimeStamp(ctx context.Context, courseProgress *domain.User_Course_Progress) error {

	id, err := lp.repo.GetUserProgressCourseIdFromCourseIdAndUserId(ctx, courseProgress.CourseID, courseProgress.UserId)

	if err != nil {
		return err

	}

	err = lp.repo.UpdateUserProgressCourseTimeStamp(ctx, id, *courseProgress.LastAccessedLessonID)

	if err != nil {
		return err

	}
	return nil

}

func (lp *ProgressTrackingService) InsertForLessonProgress(ctx context.Context, lessProgress *domain.User_Lesson_Progress) (*domain.User_Lesson_Progress, error) {

	err := lp.enrollservice.IsStudentEnrolled(ctx, lessProgress.UserId, lessProgress.CourseId)

	if err != nil {
		return nil, err
	}

	chapter_id, err := lp.LessonService.GetChapterIDFromLessonID(ctx, lessProgress.LessonId)
	if err != nil {
		return nil, err
	}

	lessProgress.ID = uuid.New()

	// Insert lesson progress
	lsstrack, err := lp.repo.InsertIntoUserLessonProgress(ctx, lessProgress)
	if err != nil {
		return nil, err
	}

	// Enqueue job for progress calculation
	lp.jobService.CreateJob("calculate-progress", domain.JobPayload{
		UserID:   lessProgress.UserId,
		CourseID: lessProgress.CourseId,
	})

	// Enqueue job for chapter completion check
	lp.jobService.CreateJob("check-chapter-completion", domain.JobPayload{
		UserID:    lessProgress.UserId,
		LessonID:  lessProgress.LessonId,
		CourseID:  lessProgress.CourseId,
		ChapterID: chapter_id,
	})

	return lsstrack, nil
}

func (lp *ProgressTrackingService) GetProgressPercentage(ctx context.Context, ucp *domain.User_Course_Progress) (*domain.User_Course_Progress, error) {

	totalNumberOfLesson, err := lp.LessonService.GetLessonCountByCourseID(ctx, ucp.CourseID)
	if err != nil {
		return nil, err
	}

	if totalNumberOfLesson == 0 {
		return nil, errors.New("totalNumberOfLesson is zero, cannot calculate progress")
	}

	lessonCompleted, err := lp.repo.GetCompletedLessonCountByCourseID(ctx, ucp.UserId, ucp.CourseID)
	if err != nil {
		return nil, err
	}

	Progress_percent := float64(lessonCompleted) / float64(totalNumberOfLesson) * 100

	fmt.Println(Progress_percent)

	ucp.ProgressPercentage = Progress_percent

	err = lp.repo.UpdateCourseProgressPercent(ctx, ucp)
	if err != nil {
		return nil, err
	}
	if ucp.ProgressPercentage == 100.00 {

		ratings := &domain.Rating{
			UserID:   ucp.UserId,
			CourseID: ucp.CourseID,
		}
		_, err = lp.RatingService.CreateRatings(ctx, ratings)
		if err != nil {
			return nil, err
		}

		email, err := lp.UserService.GetEmailFromUserID(ctx, ucp.UserId)
		if err != nil {
			return nil, err
		}
		err = lp.EmailService.SendReviewEmail(email, ratings.RatingToken)
		if err != nil {
			return nil, err
		}

		err = lp.repo.UpdateCourseToCompleted(ctx, ucp)
		if err != nil {
			return nil, err
		}

	}

	return ucp, nil

}

func (lp *ProgressTrackingService) IsChapterCompleted(ctx context.Context, ev *domain.Event) (bool, error) {

	lesson_count, err := lp.LessonService.GetLessonCountByChapterId(ctx, ev.ChapterID)
	if err != nil {
		return false, err
	}
	fmt.Println("this chapter has this much of lesson", lesson_count)

	completed_lesson, err := lp.repo.GetCountOfCompletedLessonsByChapterID(ctx, ev.UserID, ev.ChapterID)
	if err != nil {
		return false, err
	}
	fmt.Println("this is the completed_lesson count by user", completed_lesson)

	if lesson_count != completed_lesson {
		return false, nil
	}

	progess := domain.User_Chapter_Progress{
		ID:           uuid.New(),
		ChapterID:    ev.ChapterID,
		CourseID:     ev.CourseID,
		UserID:       ev.UserID,
		Is_Completed: true,
	}

	_, err = lp.repo.InsertIntoChapterProgress(ctx, &progess)

	if err != nil {
		return false, err
	}

	return true, nil
}
