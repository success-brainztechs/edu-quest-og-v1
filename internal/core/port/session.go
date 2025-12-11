package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type SessionRepostory interface {

	//GetInstructorProfile(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfileDetails, error)
	CreateSessionBooking(ctx context.Context, booking *domain.Bookings) (*domain.Bookings, error)
	GetInstructorPriceFromProfileID(ctx context.Context, profileID uuid.UUID) (float64, error)
	GetAllSessionBookingList(ctx context.Context) ([]domain.SessionList, error)
	UpdateSessionBookings(ctx context.Context, booking *domain.Bookings) (*domain.Bookings, error)
	GetTutorBookings(ctx context.Context, tutorID uuid.UUID) ([]*domain.TutorSessionBooking, error)
	GetSessionBookingbyID(ctx context.Context, bookingID uuid.UUID) (*domain.SessionList, error)
	GetNumberOfBookingsfromTutorID(ctx context.Context, tutorID uuid.UUID) (int, error)
	UpcomingBookingsfromTutorID(ctx context.Context, tutorID uuid.UUID) (int, error)
	GetRevenueFromTutorID(ctx context.Context, tutorID uuid.UUID) (float64, error)
	GetSessionSummary(ctx context.Context) (*domain.BookingStats, error)
	GetInstructorProfileFromProfileID(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfile, error)
	AddMeetLink(ctx context.Context, booking *domain.Bookings) error
	GetStudentSessionBookings(ctx context.Context, studentID uuid.UUID) ([]*domain.StudentSessionBooking, error)
	GetInstructors(ctx context.Context, search string) ([]domain.InstructorProfile, error)
	GetStudentsAttended(ctx context.Context, tutorID uuid.UUID) (int, error)
	GetUpcomingSessions(ctx context.Context, tutorID uuid.UUID) (int, error)
	GetSessionsCompleted(ctx context.Context, tutorID uuid.UUID) (int, error)
	GetTotalSessionsScheduled(ctx context.Context, tutorID uuid.UUID) (int, error)
	GetSessionStatsForStudent(ctx context.Context, studentID uuid.UUID) (*domain.SessionStatsForStudent, error)
	GetInstructorsCursor(ctx context.Context, search string, limit uint64, cursorCreatedAt string, cursorID string) ([]domain.InstructorProfile, error)
}
type SessionService interface {
	GetInstructors(ctx context.Context, search string) ([]domain.InstructorProfile, error)
	GetInstructorsCursor(ctx context.Context, search string, cursor string, limit uint64) (*domain.PaginatedInstructorsResponse, error)
	//GetInstructorProfile(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfileDetails, error)
	CreateSessionBooking(ctx context.Context, booking *domain.Bookings) (*domain.Bookings, error)
	GetAllSessionBookingList(ctx context.Context) ([]domain.SessionList, error)
	UpdateSessionBookings(ctx context.Context, booking *domain.Bookings) error
	GetTutorBookings(ctx context.Context, tutorID uuid.UUID) ([]*domain.TutorSessionBooking, error)
	MarkAsComplete(ctx context.Context, booking *domain.Bookings) error
	AddMeetLink(ctx context.Context, booking *domain.Bookings) error
	GetTutorStats(ctx context.Context, tutorID uuid.UUID) (*domain.TutorStats, error)
	GetSessionSummary(ctx context.Context) (*domain.BookingStats, error)
	GetInstructorProfileFromProfileID(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfile, error)
	GetStudentSessionBookings(ctx context.Context, studentID uuid.UUID) ([]*domain.StudentSessionBooking, error)
	GetSessionStats(ctx context.Context, tutorID uuid.UUID) (*domain.SessionStats, error)
	GetSessionStatsForStudent(ctx context.Context, studentID uuid.UUID) (*domain.SessionStatsForStudent, error)
	GetSessionBookingbyID(ctx context.Context, bookingID uuid.UUID) (*domain.SessionList, error)
}
