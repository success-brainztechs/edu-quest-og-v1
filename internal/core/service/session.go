package service

import (
	"context"
	"fmt"
	"log"
	"sort"
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type SessionService struct {
	repo                port.SessionRepostory
	userService         port.UserService
	AwsService          port.AwsService
	PaymentService      port.PaymentService
	NotificationService port.NotificationService
}

func NewSessionService(repo port.SessionRepostory, us port.UserService, aws port.AwsService, paymentService port.PaymentService, notificationService port.NotificationService) *SessionService {
	return &SessionService{
		repo:                repo,
		userService:         us,
		AwsService:          aws,
		PaymentService:      paymentService,
		NotificationService: notificationService,
	}
}

type TimeRange struct {
	Start string
	End   string
}

func generateHourlyRanges(start, end time.Time) []string {
	var slots []string
	current := start
	for current.Before(end) {
		slots = append(slots, current.Format("15:04")) // 24-hour format: "06:00", "07:00"
		current = current.Add(time.Hour)
	}
	return slots
}

func (s *SessionService) GetInstructorProfileFromProfileID(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfile, error) {

	profile, err := s.repo.GetInstructorProfileFromProfileID(ctx, profileID)
	if err != nil {
		return nil, err
	}

	for i := range profile.Availability {
		var expanded []string

		for _, slot := range profile.Availability[i].AvailableData {
			layout := "15:04"
			from, err := time.ParseInLocation(layout, slot.From, time.UTC)
			if err != nil {
				return nil, err
			}
			to, err := time.ParseInLocation(layout, slot.To, time.UTC)
			if err != nil {
				return nil, err
			}

			expanded = append(expanded, generateHourlyRanges(from, to)...)
		}

		profile.Availability[i].AvailableSlots = expanded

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

	ok, err := s.userService.IsEmailVerified(ctx, booking.StudentID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrSessionBooking
	}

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
	go func(booking *domain.Bookings) {

		ctx := context.Background()
		notifInAdmin := &domain.Notification{
			Title:     "Session Booking Pending",
			Subtitle:  "A student has requested a session.Confirm or reject the booking.",
			Channel:   "in-app",
			EventType: "session_booking",
			Category:  "message",
			Status:    "unread",
			Receiver: domain.MapType{
				"role": "ROLE_ADMIN",
			},
		}

		if _, err := s.NotificationService.CreateNotification(ctx, notifInAdmin); err != nil {
			log.Println("notification error:", err)
		}
	}(booking)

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

	bookedResult, err := s.repo.UpdateSessionBookings(ctx, booking)
	if err != nil {
		return err
	}
	go func(booking *domain.Bookings) {

		ctx := context.Background()

		var Title, Subtitle string

		if booking.BookingStatus == "rejected" {
			Title = "Booking Rejected"
			Subtitle = fmt.Sprintf("Your booking of booking times %s been rejected due to %s", booking.BookedTimes, booking.AdminRemarks)
		} else if booking.BookingStatus == "confirmed" {
			Title = "Booking Confirmed"
			Subtitle = fmt.Sprintf("Your booking of booking times %s been confirmed.Enjoy your session", booking.BookedTimes)
		}

		notifInAppStudent := &domain.Notification{
			Title:      Title,
			Subtitle:   Subtitle,
			Channel:    "in-app",
			EventType:  "session_booking",
			Category:   "message",
			Status:     "unread",
			ReceiverID: booking.StudentID,
		}
		notifInAppTutor := &domain.Notification{
			Title:      Title,
			Subtitle:   Subtitle,
			Channel:    "in-app",
			EventType:  "session_booking",
			Category:   "message",
			Status:     "unread",
			ReceiverID: booking.TutorID,
		}
		if _, err := s.NotificationService.CreateNotification(ctx, notifInAppTutor); err != nil {
			log.Println("notification error:", err)
		}
		if _, err := s.NotificationService.CreateNotification(ctx, notifInAppStudent); err != nil {
			log.Println("notification error:", err)
		}
	}(bookedResult)
	return nil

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
	_, err = s.repo.UpdateSessionBookings(ctx, booking)
	if err != nil {
		return err
	}
	return nil
}
func (s *SessionService) GetTutorBookings(ctx context.Context, tutorID uuid.UUID) ([]*domain.TutorSessionBooking, error) {
	return s.repo.GetTutorBookings(ctx, tutorID)
}
func (s *SessionService) AddMeetLink(ctx context.Context, booking *domain.Bookings) error {
	return s.repo.AddMeetLink(ctx, booking)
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
func (s *SessionService) GetInstructors(ctx context.Context) ([]domain.InstructorProfile, error) {
	return s.repo.GetInstructors(ctx)
}
func (s *SessionService) GetStudentSessionBookings(ctx context.Context, studentID uuid.UUID) ([]*domain.StudentSessionBooking, error) {
	bookings, err := s.repo.GetStudentSessionBookings(ctx, studentID)
	if err != nil {
		return nil, err
	}
	for _, books := range bookings {

		if books.TeacherProfilePic == "" {
			continue
		}

		profilePresignedURL, err := s.AwsService.GetPreSignedURLRead(books.TeacherProfilePic)
		if err != nil {
			return nil, err
		}
		books.TeacherProfilePic = profilePresignedURL
	}
	return bookings, nil
}
