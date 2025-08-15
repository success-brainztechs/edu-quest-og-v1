package service

import (
	"context"
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type SessionService struct {
	repo        port.SessionRepostory
	userService port.UserService
}

func NewSessionService(repo port.SessionRepostory, us port.UserService) *SessionService {
	return &SessionService{
		repo:        repo,
		userService: us,
	}
}
func (s *SessionService) GetInstructors(ctx context.Context) ([]domain.InstructorProfile, error) {
	return s.repo.GetInstructors(ctx)
}
func (s *SessionService) GetInstructorsBYProfileID(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfile, error) {
	return s.repo.GetInstructorsBYProfileID(ctx, profileID)
}

type TimeRange struct {
	Start string
	End   string
}

func generateHourlyRanges(start, end time.Time) []string {
	var ranges []string
	current := start

	for !current.After(end) {
		ranges = append(ranges, current.Format("15:04"))
		current = current.Add(time.Hour)
	}
	return ranges
}
func (s *SessionService) GetInstructorProfile(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfileDetails, error) {
	profile, err := s.repo.GetInstructorProfile(ctx, profileID)
	if err != nil {
		return nil, err
	}

	for day, availability_time := range profile.AvailabilityData {

		for _, slot := range availability_time.AvailableTime {
			layout := "15:04"

			from, err := time.Parse(layout, slot.From)
			if err != nil {
				return nil, err
			}

			to, err := time.Parse(layout, slot.To)
			if err != nil {
				return nil, err
			}
			hourlyRanges := generateHourlyRanges(from, to)

			profile.AvailabilityData[day].AvailableSlots = hourlyRanges

		}

	}
	return profile, nil
}
func (s *SessionService) CreateSessionBooking(ctx context.Context, booking *domain.Bookings) (*domain.Bookings, error) {

	TutorUserID, err := s.userService.GetUserIdByProfileId(ctx, booking.TutorID)
	if err != nil {
		return nil, err
	}
	booking.TutorID = *TutorUserID

	return s.repo.CreateSessionBooking(ctx, booking)

}
