package domain

import (
	"github.com/google/uuid"
)

// JobPayload represents the structured payload for job processing.
type JobPayload struct {
	UserID           uuid.UUID     `json:"user_id"`
	InstructorRating uuid.UUID     `json:"instructor_id"`
	LessonID         uuid.UUID     `json:"lesson_id"`
	CourseID         uuid.UUID     `json:"course_id"`
	ChapterID        uuid.UUID     `json:"chapter_id"`
	Profile          UserAggregate `json:"customer_profile"`
	Token            uuid.UUID     `json:"token"`
}

// Job represents a background job event with an associated event name.
type Job struct {
	ID        int        `json:"id"`
	EventName string     `json:"event_name"`
	Payload   JobPayload `json:"payload"` // Use structured payload instead of string
}
