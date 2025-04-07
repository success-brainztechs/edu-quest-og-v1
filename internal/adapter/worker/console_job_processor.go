package worker

import (
	"context"
	"fmt"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
)

// ConsoleJobProcessor is an adapter that processes jobs by printing to the console.
type ConsoleJobProcessor struct {
	ProgressService port.ProgressTrackingService
}

// NewConsoleJobProcessor creates a new ConsoleJobProcessor.
func NewConsoleJobProcessor(ps port.ProgressTrackingService) *ConsoleJobProcessor {
	return &ConsoleJobProcessor{ProgressService: ps}
}

// Process implements the JobProcessor interface.
// It delegates processing based on the job's EventName.
func (p *ConsoleJobProcessor) Process(job domain.Job) error {
	switch job.EventName {
	case "calculate-progress":
		return p.processCalculateProgress(job)
	case "check-chapter-completion":
		return p.processCheckChapterCompletion(job)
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
	progress := &domain.User_Course_Progress{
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

func StartJobWorker(jobChan <-chan domain.Job, processor port.JobProcessor) {
	go func() {
		for job := range jobChan {
			if err := processor.Process(job); err != nil {
				fmt.Printf("Error processing job %d: %v\n", job.ID, err)
			}
		}
	}()
}
