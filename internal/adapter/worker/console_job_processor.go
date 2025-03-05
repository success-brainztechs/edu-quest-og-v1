package worker

import (
	"fmt"
	"time"

	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

// ConsoleJobProcessor is an adapter that processes jobs by printing to the console.
type ConsoleJobProcessor struct{}

// NewConsoleJobProcessor creates a new ConsoleJobProcessor.
func NewConsoleJobProcessor() port.JobProcessor {
	return &ConsoleJobProcessor{}
}

// Process implements the JobProcessor interface.
// It delegates processing based on the job's EventName.
func (p *ConsoleJobProcessor) Process(job domain.Job) error {
	switch job.EventName {
	case "check-mark-as-completed":
		return p.processCheckMarkAsCompleted(job)
	default:
		fmt.Printf("Worker: Unknown event '%s' for job %d\n", job.EventName, job.ID)
	}
	return nil
}

// processCheckMarkAsCompleted simulates processing a "check-mark-as-completed" event.
func (p *ConsoleJobProcessor) processCheckMarkAsCompleted(job domain.Job) error {
	fmt.Printf("Worker: Starting 'check-mark-as-completed' for job %d with payload: %s\n", job.ID, job.Payload)
	// Simulate a time-consuming task.
	time.Sleep(1 * time.Second)
	fmt.Printf("Worker: Completed 'check-mark-as-completed' for job %d\n", job.ID)
	return nil
}

// StartJobWorker listens on the job channel and processes jobs using the provided JobProcessor.
func StartJobWorker(jobChan <-chan domain.Job, processor port.JobProcessor) {
	go func() {
		for job := range jobChan {
			if err := processor.Process(job); err != nil {
				fmt.Printf("Error processing job %d: %v\n", job.ID, err)
			}
		}
	}()
}
