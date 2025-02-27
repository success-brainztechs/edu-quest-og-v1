package domain

// Job represents a background job event with an associated event name.
type Job struct {
	ID        int
	EventName string
	Payload   string
}
