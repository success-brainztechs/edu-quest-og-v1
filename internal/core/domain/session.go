package domain

import "github.com/google/uuid"

type InstructorProfile struct {
	ProfileID           uuid.UUID
	InstructorRating    float64
	YearsOfExperience   string
	InstructorVideoUrl  string
	ProfilePic          string
	InstructorFirstName string
	InstructorLastName  string
	Bio                 string
	Location            string
	Languages           []string
	Categories          []string
	Availability        []AvailabilityPerDay
	HourlyBaseRate      float64
}
