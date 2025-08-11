package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type RatingsRepository interface {
	CreateRatings(ctx context.Context, ratings *domain.Rating) (*domain.Rating, error)
	UpdateRatings(ctx context.Context, ratings *domain.Rating) error
	DeleteRatingsToken(ctx context.Context, id uuid.UUID) error
	GetCourseIDFromRatingToken(ctx context.Context, ratingToken uuid.UUID) (uuid.UUID, error)
	GetRatingByTokenIfValid(ctx context.Context, token uuid.UUID) (*domain.Rating, bool, error)
	GetCourseRating(ctx context.Context) ([]*domain.CourseRating, error)
}
type RatingService interface {
	CreateRatings(ctx context.Context, ratings *domain.Rating) (*domain.Rating, error)
	UpdateRatings(ctx context.Context, ratings *domain.Rating) error
	DeleteRatingsToken(ctx context.Context, id uuid.UUID) error
	GetCourseIDFromRatingToken(ctx context.Context, ratingToken uuid.UUID) (uuid.UUID, error)
	GetRatingByTokenIfValid(ctx context.Context, token uuid.UUID) (*domain.Rating, bool, error)
	GetCourseRating(ctx context.Context) ([]*domain.CourseRating, error)
}
