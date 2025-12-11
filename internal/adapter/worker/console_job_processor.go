package worker

import (
	"context"
	"fmt"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
)

// ConsoleJobProcessor is an adapter that processes jobs by printing to the console.
type ConsoleJobProcessor struct {
	ProgressService     port.ProgressTrackingService
	UserService         port.UserService
	EmailService        port.EmailService
	CourseService       port.CourseService
	NotificationService port.NotificationService
}

// NewConsoleJobProcessor creates a new ConsoleJobProcessor.
func NewConsoleJobProcessor(ps port.ProgressTrackingService, us port.UserService, es port.EmailService, cs port.CourseService, ns port.NotificationService) *ConsoleJobProcessor {
	return &ConsoleJobProcessor{
		ProgressService:     ps,
		UserService:         us,
		EmailService:        es,
		CourseService:       cs,
		NotificationService: ns,
	}
}

// Process implements the JobProcessor interface.
// It delegates processing based on the job's EventName.
func (p *ConsoleJobProcessor) Process(job domain.Job) error {
	switch job.EventName {
	case "calculate-progress":
		return p.processCalculateProgress(job)
	case "check-chapter-completion":
		return p.processCheckChapterCompletion(job)
	case "check-for-unverified-profile":
		var token uuid.UUID
		return p.processCheckUnverifiedProfile(job, token)
	case "proceess-signup-email":
		return p.processSendRegisterEmail(job)
	case "process-update-course-rating":
		return p.processUpdateCourseRating(job)
	case "process-update-instructor-rating":
		return p.processUpdateInstructorRating(job)
	case "process-update-session-rating":
		return p.processUpdateSessionRating(job)
	default:
		fmt.Printf("Worker: Unknown event '%s' for job %d\n", job.EventName, job.ID)
	}
	return nil
}

// Process function to calculate progress percentage
func (p *ConsoleJobProcessor) processCalculateProgress(job domain.Job) error {
	fmt.Printf("Worker: Processing 'calculate-progress' job %d\n", job.ID)

	// Call GetProgressPercentage
	ctx := context.Background()
	progress := &domain.UserCourseProgress{
		UserId:   job.Payload.UserID,
		CourseID: job.Payload.CourseID,
	}

	_, err := p.ProgressService.GetProgressPercentage(ctx, progress)
	if err != nil {
		fmt.Printf("Error processing progress calculation: %v\n", err)
		return err
	}

	fmt.Println("Worker: Successfully calculated progress percentage.")
	return nil
}

// Process function to check if a chapter is completed
func (p *ConsoleJobProcessor) processCheckChapterCompletion(job domain.Job) error {
	fmt.Printf("Worker: Processing 'check-chapter-completion' job %d\n", job.ID)

	// Call IsChapterCompleted
	ctx := context.Background()
	lessonProgress := &domain.Event{
		UserID:    job.Payload.UserID,
		LessonID:  job.Payload.LessonID,
		CourseID:  job.Payload.CourseID,
		ChapterID: job.Payload.ChapterID,
	}

	isCompleted, err := p.ProgressService.IsChapterCompleted(ctx, lessonProgress)
	if err != nil {
		fmt.Printf("Error checking chapter completion: %v\n", err)
		return err
	}

	if isCompleted {
		fmt.Println("Worker: Chapter is marked as completed.")
	} else {
		fmt.Println("Worker: Chapter is not yet completed.")
	}

	return nil
}

func (p *ConsoleJobProcessor) processCheckUnverifiedProfile(job domain.Job, verifyToken uuid.UUID) error {

	fmt.Printf("Worker: Processing 'check-unverified-profile' job %d\n", job.ID)

	ctx := context.Background()

	unverifiledProfiles, err := p.UserService.GetUnverifiedProfiles(ctx)
	if err != nil {
		fmt.Printf("Error in getting unverified profile: %v\n", err)
		return err
	}

	for _, profile := range unverifiledProfiles {
		verifyToken, err := p.UserService.GetOtpFromProfileID(ctx, profile.ID)
		if err != nil {
			fmt.Printf("Error in sending unverified profile: %v\n", err)
			return err
		}

		err = p.EmailService.EmailForUnverifiedProfile(&profile, verifyToken)
		if err != nil {
			fmt.Printf("Error in sending unverified profile: %v\n", err)
			return err
		}

	}
	return nil
}

func (p *ConsoleJobProcessor) processSendRegisterEmail(job domain.Job) error {

	fmt.Printf("Worker: Processing 'processSendRegisterEmail' job %d\n", job.ID)

	ctx := context.Background()
	otp := &domain.OTP{
		CustomerProfileID: job.Payload.Profile.Profile.ID,
		Token:             uuid.New(),
	}
	_, err := p.UserService.CreateOTP(ctx, otp)
	if err != nil {
		fmt.Printf("Error in creating otp : %v\n", err)
		return err
	}

	//call email service here
	err = p.EmailService.SignUpEmail(&job.Payload.Profile, otp.Token)
	if err != nil {
		fmt.Printf("Error in sending email profile: %v\n", err)
		return err
	}
	return nil

}

func (p *ConsoleJobProcessor) processUpdateCourseRating(job domain.Job) error {

	fmt.Printf("Worker: Processing 'process-update-course-rating' job %d\n", job.ID)

	ctx := context.Background()

	err := p.CourseService.UpdateCourseRating(ctx)
	if err != nil {
		fmt.Printf("Error update-course-rating: %v\n", err)
		return err

	}
	return nil

}

func (p *ConsoleJobProcessor) processUpdateInstructorRating(job domain.Job) error {

	fmt.Printf("Worker: Processing 'process-update-instructor-rating' job %d\n", job.ID)

	ctx := context.Background()

	err := p.UserService.UpdateInstructorOverallRating(ctx)
	if err != nil {
		fmt.Printf("Error update-instructor-rating: %v\n", err)
		return err

	}
	return nil

}
func (p *ConsoleJobProcessor) processUpdateSessionRating(job domain.Job) error {

	fmt.Printf("Worker: Processing 'process-update-session-rating' job %d\n", job.ID)

	ctx := context.Background()

	err := p.UserService.UpdateSessionInstructorRating(ctx)
	if err != nil {
		fmt.Printf("Error update-instructor-rating: %v\n", err)
		return err

	}
	return nil

}

func StarUnverifiedProfileCronJobs(jobChan chan<- domain.Job) {
	c := cron.New()

	_, err := c.AddFunc("0 2 * * *", func() {
		fmt.Println("Cron: Enqueuing 'check-for-unverified-profile' job")

		job := domain.Job{

			EventName: "check-for-unverified-profile",
			Payload:   domain.JobPayload{},
		}

		jobChan <- job
	})

	if err != nil {
		fmt.Printf("Cron setup failed: %v\n", err)
		return
	}

	c.Start()
}
func StartJobWorker(jobChan <-chan domain.Job, processor port.JobProcessor) {
	go func() {
		for job := range jobChan {
			if err := processor.Process(job); err != nil {
				fmt.Printf("Error processing job %d: %v\n", job.ID, err)
			}
		}
	}()
}
