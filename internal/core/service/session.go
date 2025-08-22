package service

import (
	"context"
	"sort"
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type SessionService struct {
	repo           port.SessionRepostory
	userService    port.UserService
	AwsService     port.AwsService
	PaymentService port.PaymentService
}

func NewSessionService(repo port.SessionRepostory, us port.UserService, aws port.AwsService, paymentService port.PaymentService) *SessionService {
	return &SessionService{
		repo:           repo,
		userService:    us,
		AwsService:     aws,
		PaymentService: paymentService,
	}
}
func (s *SessionService) GetInstructors(ctx context.Context) ([]domain.InstructorProfile, error) {
	return s.repo.GetInstructors(ctx)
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
	TutorPrice, err := s.repo.GetInstructorPriceFromProfileID(ctx, booking.TutorID)
	if err != nil {
		return nil, err
	}
	TutorUserID, err := s.userService.GetUserIdByProfileId(ctx, booking.TutorID)
	if err != nil {
		return nil, err
	}
	booking.TutorID = *TutorUserID
	lenBookTimes := len(booking.BookedTimes)

	booking.SessionPrice = TutorPrice * float64(lenBookTimes)

	_, err = s.repo.CreateSessionBooking(ctx, booking)
	if err != nil {
		return nil, err
	}

	payment := domain.Payment{
		UserID:        booking.TutorID,
		PaymentType:   "Khalti",
		ReferenceID:   booking.ID,
		Amount:        booking.SessionPrice,
		ReferenceType: "session_booking",
		Status:        "completed",
		PaymentMethod: "wallet",
	}

	_, err = s.PaymentService.CreatePaymentRecord(ctx, &payment)
	if err != nil {
		return nil, err
	}
	return booking, nil

}
func (s *SessionService) GetAllSessionBookingList(ctx context.Context) ([]domain.SessionList, error) {
	return s.repo.GetAllSessionBookingList(ctx)
}
func (s *SessionService) UpdateSessionBookings(ctx context.Context, booking *domain.Bookings) error {
	if booking.UploadFile != "" {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(booking.UploadFile)
		if err != nil {
			return err
		}
		booking.UploadFile = presignedURL
	}

	return s.repo.UpdateSessionBookings(ctx, booking)
}
func (s *SessionService) MarkAsComplete(ctx context.Context, booking *domain.Bookings) error {
	//check for time
	session, err := s.repo.GetSessionBookingbyID(ctx, booking.ID)
	if err != nil {
		return err
	}
	date := session.BookedDate

	sort.Strings(session.BookedTimes)

	parsedTime, err := time.Parse("15:04", session.BookedTimes[0])
	if err != nil {
		panic(err)
	}
	combined := time.Date(
		date.Year(),
		date.Month(),
		date.Day(),
		parsedTime.Hour(),
		parsedTime.Minute(),
		0, 0,
		date.Location(),
	)

	if combined.After(time.Now()) {
		return domain.ErrCannotMarkComplete
	}

	booking.BookingStatus = "completed"
	return s.repo.UpdateSessionBookings(ctx, booking)
}
func (s *SessionService) GetTutorBookings(ctx context.Context, tutorID uuid.UUID) ([]*domain.TutorSessionBooking, error) {
	return s.repo.GetTutorBookings(ctx, tutorID)
}
func (s *SessionService) AddMeetLink(ctx context.Context, booking *domain.Bookings) error {
	return s.repo.UpdateSessionBookings(ctx, booking)
}
func (s *SessionService) GetTutorStats(ctx context.Context, tutorID uuid.UUID) (*domain.TutorStats, error) {

	bookingCount, err := s.repo.GetNumberOfBookingsfromTutorID(ctx, tutorID)
	if err != nil {
		return nil, err
	}
	revenue, err := s.repo.GetRevenueFromTutorID(ctx, tutorID)
	if err != nil {
		return nil, err
	}
	upcomingBooking, err := s.repo.UpcomingBookingsfromTutorID(ctx, tutorID)
	if err != nil {
		return nil, err
	}

	stats := &domain.TutorStats{
		UpcomingBookings: upcomingBooking,
		Revenue:          revenue,
		NumberOfBookings: bookingCount,
	}
	return stats, nil

}
func (s *SessionService) GetSessionSummary(ctx context.Context) (*domain.BookingStats, error) {
	return s.repo.GetSessionSummary(ctx)
}
