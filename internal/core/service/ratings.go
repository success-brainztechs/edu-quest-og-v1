package service

import (
	"context"
	"fmt"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type RatingsService struct {
	repo          port.RatingsRepository
	courseService port.CourseService
	EmailService  port.EmailService
}

func NewRatingsService(repo port.RatingsRepository, cs port.CourseService, es port.EmailService) *RatingsService {
	return &RatingsService{
		repo:          repo,
		courseService: cs,
		EmailService:  es,
	}
}

func (s *RatingsService) CreateRatings(ctx context.Context, ratings *domain.Rating) (*domain.Rating, error) {

	Newtoken := uuid.New()

	ratings.RatingToken = Newtoken

	return s.repo.CreateRatings(ctx, ratings)

}
func (s *RatingsService) GetRatingByTokenIfValid(ctx context.Context, token uuid.UUID) (*domain.Rating, bool, error) {
	return s.repo.GetRatingByTokenIfValid(ctx, token)
}
func (s *RatingsService) GetCourseIDFromRatingToken(ctx context.Context, ratingToken uuid.UUID) (uuid.UUID, error) {
	return s.repo.GetCourseIDFromRatingToken(ctx, ratingToken)
}
func (s *RatingsService) UpdateRatings(ctx context.Context, ratings *domain.Rating) error {

	r, ok, err := s.repo.GetRatingByTokenIfValid(ctx, ratings.RatingToken)
	if !ok {
		return domain.ErrExpiredToken
	}
	if err != nil {
		return err
	}
	ratings.CourseID = r.CourseID
	ratings.UserID = r.UserID

	overAllrating := float64(ratings.Clarity+ratings.Engagement+ratings.TeachingStyle+ratings.Usefulness+ratings.ValueForMoney) / 5
	fmt.Println("overall rating ", overAllrating)
	ratings.Overall = overAllrating

	err = s.repo.UpdateRatings(ctx, ratings)
	if err != nil {
		return err
	}

	coursewithInstructorDetail, err := s.courseService.GetCourseWithInstructorByID(ctx, ratings.CourseID)
	if err != nil {
		return err
	}

	err = s.EmailService.RatingEmailForInstructor(coursewithInstructorDetail, *ratings)
	if err != nil {

		return err
	}

	err = s.repo.DeleteRatingsToken(ctx, ratings.RatingToken)
	if err != nil {
		return err
	}
	return nil
}
func (s *RatingsService) DeleteRatingsToken(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteRatingsToken(ctx, id)
}
func (s *RatingsService) GetCourseRating(ctx context.Context) ([]*domain.CourseRating, error) {
	return s.repo.GetCourseRating(ctx)
}
