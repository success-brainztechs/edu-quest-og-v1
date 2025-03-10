package port

import (
	"main.go/internal/core/domain"
)

// JobProcessor defines a port for processing jobs.
type JobProcessor interface {
	Process(job domain.Job) error
}

type JobService interface {
	CreateJob(eventName string, payload domain.JobPayload)
}
