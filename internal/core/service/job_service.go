package service

import (
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

// JobService is a domain service that creates jobs.
type JobService struct {
	JobOutput chan<- domain.Job
}

// NewJobService creates a new JobService.
func NewJobService(output chan<- domain.Job) *JobService {
	return &JobService{JobOutput: output}
}

// CreateJob generates a new job with the given event name and payload.
func (s *JobService) CreateJob(eventName string, payload domain.JobPayload) {
	job := domain.Job{
		ID:        generateJobID(),
		EventName: eventName,
		Payload:   payload,
	}
	// Send the job to the output channel (adapter port).
	s.JobOutput <- job
}

// Dummy job ID generator for demonstration.
var idCounter int

func generateJobID() int {
	idCounter++
	return idCounter
}
