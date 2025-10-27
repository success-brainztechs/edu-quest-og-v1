package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type ProgressTrackingService struct {
	repo                port.ProgressTrackingRepository
	enrollservice       port.EnrollmentService
	LessonService       port.LessonService
	jobService          port.JobService
	RatingService       port.RatingService
	EmailService        port.EmailService
	UserService         port.UserService
	notificationService port.NotificationService
	CourseService       port.CourseService
}

func NewProgressTrackingService(
	Repo port.ProgressTrackingRepository,
	enrollservice port.EnrollmentService,
	ls port.LessonService,
	js port.JobService,
	rs port.RatingService,
	es port.EmailService,
	us port.UserService,
	ns port.NotificationService,
	cs port.CourseService,
) *ProgressTrackingService {
	return &ProgressTrackingService{repo: Repo,
		enrollservice:       enrollservice,
		LessonService:       ls,
		jobService:          js,
		RatingService:       rs,
		EmailService:        es,
		UserService:         us,
		notificationService: ns,
		CourseService:       cs,
	}
}

func (lp *ProgressTrackingService) UpdateUserCourseProgressTimeStamp(ctx context.Context, courseProgress *domain.UserCourseProgress) error {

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

func (lp *ProgressTrackingService) InsertForLessonProgress(ctx context.Context, lessProgress *domain.UserLessonProgress) (*domain.UserLessonProgress, error) {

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

func (lp *ProgressTrackingService) GetProgressPercentage(ctx context.Context, ucp *domain.UserCourseProgress) (*domain.UserCourseProgress, error) {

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

	ucp.ProgressPercentage = Progress_percent

	err = lp.repo.UpdateCourseProgressPercent(ctx, ucp)
	if err != nil {
		return nil, err
	}
	if ucp.ProgressPercentage == 100.00 {

		rating := &domain.CourseRatings{
			UserID:   ucp.UserId,
			CourseID: ucp.CourseID,
		}
		cRating, err := lp.RatingService.CreateCourseRating(ctx, rating)
		if err != nil {
			return nil, err
		}

		InstructorId, err := lp.UserService.GetInstructorProfileIDFromCourseID(ctx, ucp.CourseID)
		if err != nil {
			return nil, err
		}
		instructorRating := &domain.InstructorRating{
			StudentID:    ucp.UserId,
			RatingToken:  cRating.RatingToken,
			InstructorID: InstructorId,
		}
		_, err = lp.RatingService.CreateInstructorRating(ctx, instructorRating)
		if err != nil {
			return nil, err
		}

		email, err := lp.UserService.GetEmailFromUserID(ctx, ucp.UserId)
		if err != nil {
			return nil, err
		}

		go func(rating *domain.CourseRatings, email string) {

			ctx := context.Background()
			courseDetail, err := lp.CourseService.GetCourseByID(ctx, rating.CourseID)
			if err != nil {
				log.Println("notification error:", err)

			}

			notifStudent := &domain.Notification{
				Title:      "CONGRATULATIONS ON COMPLETING THE COURSE",
				Channel:    "email",
				EventType:  "course_completed",
				Category:   "system",
				Status:     "unread",
				ReceiverID: rating.UserID,
				Receiver: domain.MapType{
					"email": email,
				},
				Metadata: domain.MapType{
					"body": map[string]any{
						"ButtonURL":  fmt.Sprintf("%s/review-rating?token=%s", os.Getenv("URL"), rating.RatingToken),
						"ButtonText": "Rate The Course",
						"Message":    fmt.Sprintf("Thanks for completing %s course!!", courseDetail.CourseTitle),
					},
				},
			}
			notifInAppStudent := &domain.Notification{
				Title:      "Course Completion",
				Subtitle:   fmt.Sprintf("Congratulations! You have completed %s course", courseDetail.CourseTitle),
				Channel:    "in-app",
				EventType:  "course_completed",
				Category:   "message",
				Status:     "unread",
				ReceiverID: rating.UserID,
			}
			if _, err := lp.notificationService.CreateNotification(ctx, notifStudent); err != nil {
				log.Println("notification error:", err)
			}
			if _, err := lp.notificationService.CreateNotification(ctx, notifInAppStudent); err != nil {
				log.Println("notification in-app error:", err)
			}
		}(rating, email)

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

	completed_lesson, err := lp.repo.GetCountOfCompletedLessonsByChapterID(ctx, ev.UserID, ev.ChapterID)
	if err != nil {
		return false, err
	}

	if lesson_count != completed_lesson {
		return false, nil
	}

	progess := domain.UserChapterProgress{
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
func (lp *ProgressTrackingService) StudentProfileStats(ctx context.Context, userID uuid.UUID) (*domain.StudentStats, error) {

	listOfDuration, err := lp.repo.GetCompletedLessonDurations(ctx, userID)
	if err != nil {
		return nil, err
	}

	var completedDuration time.Duration
	for _, lesson := range listOfDuration {
		ld, err := parseDurationString(*lesson)
		if err != nil {
			return nil, fmt.Errorf("invalid lesson duration format: %v", err)
		}
		completedDuration += ld
	}
	learningHours := math.Round(completedDuration.Hours())

	CompletedcourseCount, err := lp.repo.GetCompletedCourseCountByUserId(ctx, userID)
	if err != nil {
		return nil, err
	}

	studentStats := domain.StudentStats{
		CourseCompleted:   CompletedcourseCount,
		CertificateEarned: CompletedcourseCount,
		LearningHours:     learningHours,
	}
	return &studentStats, nil

}
