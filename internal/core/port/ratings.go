package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type RatingsRepository interface {
	UpdateRatings(ctx context.Context, ratings *domain.Rating) error
	DeleteRatingsToken(ctx context.Context, id uuid.UUID) error
	GetCourseIDFromRatingToken(ctx context.Context, ratingToken uuid.UUID) (uuid.UUID, error)
	GetRatingByTokenIfValid(ctx context.Context, token uuid.UUID) (*domain.Rating, bool, error)
	GetCourseRating(ctx context.Context) ([]*domain.CourseRating, error)
	CreateCourseRating(ctx context.Context, rating *domain.CourseRatings) (*domain.CourseRatings, error)
	CreateInstructorRating(ctx context.Context, rating *domain.InstructorRating) (*domain.InstructorRating, error)
	UpdateCourseRating(ctx context.Context, rating *domain.CourseRatings) error
	GetCourseIDFromCourseRatingToken(ctx context.Context, token uuid.UUID) (uuid.UUID, error)
	GetCourseRatingByTokenIfValid(ctx context.Context, token uuid.UUID) (*domain.CourseRatings, bool, error)
	UpdateInstructorRating(ctx context.Context, rating *domain.InstructorRating) error
	IsInstructorRatingTokenValid(ctx context.Context, token uuid.UUID) (bool, error)
	DeleteInstructorRatingsToken(ctx context.Context, rating uuid.UUID) error
	DeleteCourseRatingToken(ctx context.Context, token uuid.UUID) error
	GetInstructorRating(ctx context.Context) ([]*domain.AvgInstructorRating, error)
	GetSessionRating(ctx context.Context) ([]*domain.AvgSessionInstructorRating, error)
	GetCourseInfoFromCourseRatingToken(ctx context.Context, token uuid.UUID) (*domain.CourseInfo, error)
	CreateSessionRating(ctx context.Context, rating *domain.SessionRating) (*domain.SessionRating, error)
	UpdateSessionRating(ctx context.Context, rating *domain.SessionRating) error
	IsSessionRatingTokenValid(ctx context.Context, token uuid.UUID) (bool, error)
	DeleteSessionRatingToken(ctx context.Context, token uuid.UUID) error
	GetSessionDetailsFromRatingToken(ctx context.Context, ratingToken uuid.UUID) (*domain.SessionRatingDetails, error)

	GetSessionDetailsByRatingToken(ctx context.Context, token uuid.UUID) (*uuid.UUID, error)
}
type RatingService interface {
	UpdateRatings(ctx context.Context, ratings *domain.Rating) error
	DeleteRatingsToken(ctx context.Context, id uuid.UUID) error
	GetCourseIDFromRatingToken(ctx context.Context, ratingToken uuid.UUID) (uuid.UUID, error)
	GetRatingByTokenIfValid(ctx context.Context, token uuid.UUID) (*domain.Rating, bool, error)
	GetCourseRating(ctx context.Context) ([]*domain.CourseRating, error)
	CreateCourseRating(ctx context.Context, rating *domain.CourseRatings) (*domain.CourseRatings, error)
	CreateInstructorRating(ctx context.Context, rating *domain.InstructorRating) (*domain.InstructorRating, error)
	UpdateCourseRating(ctx context.Context, rating *domain.CourseRatings) error
	GetCourseIDFromCourseRatingToken(ctx context.Context, token uuid.UUID) (uuid.UUID, error)
	GetCourseRatingByTokenIfValid(ctx context.Context, token uuid.UUID) (*domain.CourseRatings, bool, error)
	UpdateInstructorRating(ctx context.Context, rating *domain.InstructorRating) error
	GetInstructorRating(ctx context.Context) ([]*domain.AvgInstructorRating, error)
	UpdateInstructorAndCourseRating(ctx context.Context, rating *domain.RatingAggregate) error
	GetCourseInfoFromCourseRatingToken(ctx context.Context, token uuid.UUID) (*domain.CourseInfo, error)
	UpdateSessionAndInstructorRating(ctx context.Context, rating *domain.SessionRatingAggregate) error
	GetSessionDetailsFromRatingToken(ctx context.Context, ratingToken uuid.UUID) (*domain.SessionRatingDetails, error)
}
