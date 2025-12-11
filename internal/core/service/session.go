package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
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
	ratingRepo          port.RatingsRepository
}

func NewSessionService(repo port.SessionRepostory,
	us port.UserService,
	aws port.AwsService,
	paymentService port.PaymentService,
	notificationService port.NotificationService,
	ratingRepo port.RatingsRepository) *SessionService {
	return &SessionService{
		repo:                repo,
		userService:         us,
		AwsService:          aws,
		PaymentService:      paymentService,
		NotificationService: notificationService,
		ratingRepo:          ratingRepo,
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

	InstructorProfileId, err := s.userService.GetInstructorProfileIdByUserId(ctx, *TutorUserID)
	if err != nil {

		return nil, err
	}
	UpdateRevenue := &domain.UpdateRevenueAmount{
		InstructorProfileID: *InstructorProfileId,
		Amount:              booking.SessionPrice}

	err = s.PaymentService.AddAvailableRevenue(ctx, UpdateRevenue)
	if err != nil {

		return nil, err
	}
	err = s.PaymentService.AddToTotalRevenue(ctx, UpdateRevenue)
	if err != nil {
		return nil, err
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
			Subtitle = fmt.Sprintf("Your booking of booking times %s been confirmed.Please create and share a meet link so your student can join on time.Enjoy your session!!!", booking.BookedTimes)
		}

		notifInAppStudent := &domain.Notification{
			Title:      Title,
			Subtitle:   fmt.Sprintf("Your booking of booking times %s been confirmed", booking.BookedTimes),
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

	// date := session.BookedDate

	// sort.Strings(session.BookedTimes)

	// parsedTime, err := time.Parse("15:04", session.BookedTimes[0])
	// if err != nil {
	// 	panic(err)
	// }
	// combined := time.Date(
	// 	date.Year(),
	// 	date.Month(),
	// 	date.Day(),
	// 	parsedTime.Hour(),
	// 	parsedTime.Minute(),
	// 	0, 0,
	// 	date.Location(),
	// )

	// if combined.After(time.Now()) {
	// 	return domain.ErrCannotMarkComplete
	// }
	instructorProfileID, err := s.userService.GetInstructorProfileIdByUserId(ctx, session.TutorID)
	if err != nil {
		return err
	}
	booking.BookingStatus = "completed"
	rate := domain.SessionRating{
		UserID:      session.StudentID,
		SessionID:   booking.ID,
		RatingToken: uuid.New(),
		TutorID:     *instructorProfileID,
	}

	sRating, err := s.ratingRepo.CreateSessionRating(ctx, &rate)
	if err != nil {
		return err
	}

	instructorRating := &domain.InstructorRating{
		StudentID:    session.StudentID,
		RatingToken:  sRating.RatingToken,
		InstructorID: *instructorProfileID,
	}
	_, err = s.ratingRepo.CreateInstructorRating(ctx, instructorRating)
	if err != nil {
		return err
	}

	email, err := s.userService.GetEmailFromUserID(ctx, session.StudentID)
	if err != nil {
		return err
	}

	go func(rating *domain.SessionRating, email string) {

		ctx := context.Background()

		notifStudent := &domain.Notification{
			Title:      "CONGRATULATIONS ON COMPLETING THE SESSION",
			Channel:    "email",
			EventType:  "session_completed",
			Category:   "system",
			Status:     "unread",
			ReceiverID: rating.UserID,
			Receiver: domain.MapType{
				"email": email,
			},
			Metadata: domain.MapType{
				"body": map[string]any{
					"ButtonURL":  fmt.Sprintf("%s/review-rating/session?token=%s", os.Getenv("URL"), rating.RatingToken),
					"ButtonText": "Rate The Session",
					"Message":    "Thanks for completing session. Please rate about the rating in the given url",
				},
			},
		}

		if _, err := s.NotificationService.CreateNotification(ctx, notifStudent); err != nil {
			log.Println("notification in-app error:", err)
		}
	}(sRating, email)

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
func (s *SessionService) GetInstructorsCursor(ctx context.Context, search string, cursor string, limit uint64) (*domain.PaginatedInstructorsResponse, error) {

	search = strings.TrimSpace(search)

	var cursorCreatedAt string
	var cursorID string
	if cursor != "" {
		decoded, err := base64.StdEncoding.DecodeString(cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor format: %w", err)
		}

		var cursorData domain.InstructorCursorPagination
		if err := json.Unmarshal(decoded, &cursorData); err != nil {
			return nil, fmt.Errorf("invalid cursor data: %w", err)
		}

		cursorCreatedAt = cursorData.CreatedAt.Format(time.RFC3339Nano)
		cursorID = cursorData.ID.String()
	}

	fetchLimit := limit + 1
	instructors, err := s.repo.GetInstructorsCursor(ctx, search, fetchLimit, cursorCreatedAt, cursorID)
	if err != nil {
		return nil, err
	}

	hasMore := len(instructors) > int(limit)
	if hasMore {
		instructors = instructors[:limit]
	}

	for i := range instructors {
		if instructors[i].ProfilePic != "" {
			presignedURL, err := s.AwsService.GetPreSignedURLRead(instructors[i].ProfilePic)
			if err != nil {
				return nil, err
			}
			instructors[i].ProfilePic = presignedURL
		}

		if instructors[i].IntroductionVideo != "" {
			presignedURL, err := s.AwsService.GetPreSignedURLRead(instructors[i].IntroductionVideo)
			if err != nil {
				return nil, err
			}
			instructors[i].IntroductionVideo = presignedURL
		}
	}

	resp := &domain.PaginatedInstructorsResponse{
		Instructors: instructors,
		HasMore:     hasMore,
	}
	last := instructors[len(instructors)-1]

	if hasMore {
		nextCursorData, err := json.Marshal(map[string]any{
			"created_at": last.CreatedAt,
			"id":         last.ID,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to marshal next cursor: %w", err)
		}
		nextCursor := base64.StdEncoding.EncodeToString(nextCursorData)
		resp.NextURL = nextCursor
	}

	if cursor != "" {
		first := instructors[0]
		prevCursorData, err := json.Marshal(map[string]any{
			"created_at": first.CreatedAt,
			"id":         first.ID,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to marshal prev cursor: %w", err)
		}
		prevCursor := base64.StdEncoding.EncodeToString(prevCursorData)
		resp.PreviousURL = prevCursor
	}

	return resp, nil
}
func (s *SessionService) GetInstructors(ctx context.Context, search string) ([]domain.InstructorProfile, error) {
	instructor, err := s.repo.GetInstructors(ctx, search)
	if err != nil {
		return nil, err
	}

	for i := range instructor {
		presignedURL, err := s.AwsService.GetPreSignedURLRead(instructor[i].ProfilePic)
		if err != nil {
			return nil, err
		}
		instructor[i].ProfilePic = presignedURL
	}

	return instructor, nil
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
func (s *SessionService) GetSessionStats(ctx context.Context, tutorID uuid.UUID) (*domain.SessionStats, error) {

	total, err := s.repo.GetTotalSessionsScheduled(ctx, tutorID)
	if err != nil {
		return nil, err
	}

	completed, err := s.repo.GetSessionsCompleted(ctx, tutorID)
	if err != nil {
		return nil, err
	}

	upcoming, err := s.repo.GetUpcomingSessions(ctx, tutorID)
	if err != nil {
		return nil, err
	}

	attended, err := s.repo.GetStudentsAttended(ctx, tutorID)
	if err != nil {
		return nil, err
	}

	return &domain.SessionStats{
		TotalSessionsScheduled: total,
		SessionsCompleted:      completed,
		UpcomingSessions:       upcoming,
		StudentsAttended:       attended,
	}, nil
}
func (s *SessionService) GetSessionStatsForStudent(ctx context.Context, studentID uuid.UUID) (*domain.SessionStatsForStudent, error) {
	return s.repo.GetSessionStatsForStudent(ctx, studentID)
}
func (s *SessionService) GetSessionBookingbyID(ctx context.Context, bookingID uuid.UUID) (*domain.SessionList, error) {
	return s.repo.GetSessionBookingbyID(ctx, bookingID)
}
