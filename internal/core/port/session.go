package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type SessionRepostory interface {
	GetInstructors(ctx context.Context) ([]domain.InstructorProfile, error)
	GetInstructorProfile(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfileDetails, error)
	CreateSessionBooking(ctx context.Context, booking *domain.Bookings) (*domain.Bookings, error)
	GetInstructorPriceFromProfileID(ctx context.Context, profileID uuid.UUID) (float64, error)
	GetAllSessionBookingList(ctx context.Context) ([]domain.SessionList, error)
	UpdateSessionBookings(ctx context.Context, booking *domain.Bookings) error
	GetTutorBookings(ctx context.Context, tutorID uuid.UUID) ([]*domain.TutorSessionBooking, error)
	GetSessionBookingbyID(ctx context.Context, bookingID uuid.UUID) (*domain.SessionList, error)
}
type SessionService interface {
	GetInstructors(ctx context.Context) ([]domain.InstructorProfile, error)
	GetInstructorProfile(ctx context.Context, profileID uuid.UUID) (*domain.InstructorProfileDetails, error)
	CreateSessionBooking(ctx context.Context, booking *domain.Bookings) (*domain.Bookings, error)
	GetAllSessionBookingList(ctx context.Context) ([]domain.SessionList, error)
	UpdateSessionBookings(ctx context.Context, booking *domain.Bookings) error
	GetTutorBookings(ctx context.Context, tutorID uuid.UUID) ([]*domain.TutorSessionBooking, error)
	MarkAsComplete(ctx context.Context, booking *domain.Bookings) error
	AddMeetLink(ctx context.Context, booking *domain.Bookings) error
}
