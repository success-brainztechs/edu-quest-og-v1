package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type ProgressTrackingService struct {
	repo          port.ProgressTrackingRepository
	enrollservice port.EnrollmentService
	LessonService port.LessonService
}

func NewProgressTrackingService(Repo port.ProgressTrackingRepository, enrollservice port.EnrollmentService, ls port.LessonService) *ProgressTrackingService {
	return &ProgressTrackingService{repo: Repo, enrollservice: enrollservice, LessonService: ls}
}

// func (lp *ProgressTrackingService) InsertIntoUserCourseProgress(ctx context.Context, courseProgress *domain.User_Course_Progress) (*domain.User_Course_Progress, error) {

// 	err := lp.enrollservice.IsStudentEnrolled(ctx, courseProgress.CourseID, courseProgress.UserId)
// 	if err != nil {
// 		return nil, err
// 	}

// 	courseProgress.Id = uuid.New()

// 	coursetrack, err := lp.repo.InsertIntoUserCourseProgress(ctx, courseProgress)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return coursetrack, nil

// }

func (lp *ProgressTrackingService) UpdateUserCourseProgressTimeStamp(ctx context.Context, courseProgress *domain.User_Course_Progress) error {

	id, err := lp.repo.GetUserProgressCourseIdFromCourseIdAndUserId(ctx, courseProgress.CourseID, courseProgress.UserId)

	if err != nil {
		return err

	}

	err = lp.repo.UpdateUserProgressCourseTimeStamp(ctx, id, courseProgress.LastAccessedLessonID)

	if err != nil {
		return err

	}
	return nil

}

func (lp *ProgressTrackingService) InsertForLessonProgress(ctx context.Context, lessProgress *domain.User_Lesson_Progress) (*domain.User_Lesson_Progress, error) {

	err := lp.enrollservice.IsStudentEnrolled(ctx, lessProgress.CourseId, lessProgress.UserId)
	if err != nil {
		return nil, err
	}

	lessProgress.ID = uuid.New()

	// validate lesson id

	lsstrack, err := lp.repo.InsertIntoUserLessonProgress(ctx, lessProgress)
	if err != nil {
		return nil, err
	}

	// invoke queue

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

	fmt.Println("Your total number of lessons is", totalNumberOfLesson)

	lessonCompleted, err := lp.repo.GetCompletedLessonCountByCourseID(ctx, ucp.UserId, ucp.CourseID)
	if err != nil {
		return nil, err
	}

	fmt.Println("Total completed lessons is", lessonCompleted)

	Progress_percent := float64(lessonCompleted) / float64(totalNumberOfLesson) * 100

	fmt.Println(Progress_percent)

	ucp.ProgressPercentage = Progress_percent

	err = lp.repo.UpdateCourseProgressPercent(ctx, ucp)
	if err != nil {
		return nil, err
	}

	return ucp, nil

}

func (lp *ProgressTrackingService) IsChapterCompleted(ctx context.Context, ulp *domain.User_Lesson_Progress) (bool, error) {

	chapter_id, err := lp.LessonService.GetChapterIDFromLessonID(ctx, ulp.LessonId)
	if err != nil {
		return false, err
	}

	fmt.Println("you got this chapter_id", chapter_id)
	lesson_count, err := lp.LessonService.GetLessonCountByChapterId(ctx, chapter_id)
	if err != nil {
		return false, err
	}
	fmt.Println("this chapter has this much of lesson", lesson_count)

	completed_lesson, err := lp.repo.GetCountOfCompletedLessonsByChapterID(ctx, ulp.UserId, chapter_id)
	if err != nil {
		return false, err
	}
	fmt.Println("this is the completed_lesson count by user", completed_lesson)

	if lesson_count != completed_lesson {
		return false, nil
	}
	return true, nil
}
