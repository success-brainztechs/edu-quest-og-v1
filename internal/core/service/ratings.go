package service

import (
	"context"
	"fmt"
	"html/template"
	"log"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type RatingsService struct {
	repo                port.RatingsRepository
	courseService       port.CourseService
	notificationService port.NotificationService
	SessionService      port.SessionService
	UserService         port.UserService
}

func NewRatingsService(repo port.RatingsRepository, cs port.CourseService, ns port.NotificationService, sessionService port.SessionService, us port.UserService) *RatingsService {
	return &RatingsService{
		repo:                repo,
		courseService:       cs,
		notificationService: ns,
		SessionService:      sessionService,
		UserService:         us,
	}
}

func (s *RatingsService) CreateCourseRating(ctx context.Context, rating *domain.CourseRatings) (*domain.CourseRatings, error) {

	return s.repo.CreateCourseRating(ctx, rating)

}
func (s *RatingsService) CreateInstructorRating(ctx context.Context, rating *domain.InstructorRating) (*domain.InstructorRating, error) {
	return s.repo.CreateInstructorRating(ctx, rating)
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
	ratings.Overall = overAllrating

	err = s.repo.UpdateRatings(ctx, ratings)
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

func (s *RatingsService) UpdateInstructorAndCourseRating(ctx context.Context, rating *domain.RatingAggregate) error {
	r, ok, err := s.repo.GetCourseRatingByTokenIfValid(ctx, rating.RatingToken)
	if !ok {
		return domain.ErrExpiredToken
	}
	if err != nil {
		return err
	}
	rating.CourseID = r.CourseID
	rating.UserID = r.UserID

	overAllrating := float64(rating.ContentQuality+rating.CourseDifficulty+rating.CourseOrganization+rating.PracticalValue+rating.ValueForMoney) / 5
	rating.Overall = overAllrating
	//send email
	err = s.repo.UpdateCourseRating(ctx, &rating.CourseRatings)
	if err != nil {
		return err
	}
	err = s.repo.DeleteCourseRatingToken(ctx, rating.RatingToken)
	if err != nil {
		return err
	}

	valid, err := s.repo.IsInstructorRatingTokenValid(ctx, rating.InstructorRating.RatingToken)
	if !valid {
		return domain.ErrExpiredToken
	}
	if err != nil {
		return err
	}
	overAllInstructorating := float64(rating.InstructorRating.Communication+rating.InstructorRating.Engagement+rating.InstructorRating.Responsiveness+rating.InstructorRating.Support+rating.InstructorRating.TeachingQuality) / 5
	rating.InstructorRating.Overall = overAllInstructorating

	err = s.repo.UpdateInstructorRating(ctx, &rating.InstructorRating)
	if err != nil {
		return err
	}

	err = s.repo.DeleteInstructorRatingsToken(ctx, rating.RatingToken)
	if err != nil {
		return err
	}
	courseWithInstructorDetail, err := s.courseService.GetCourseWithInstructorByID(ctx, rating.CourseID)

	if err != nil {

		return err
	}

	go func(rating *domain.RatingAggregate, courseDetails *domain.CourseWithInstructor) {
		bctx := context.Background()

		message := fmt.Sprintf(
			"Course Ratings:\n"+
				" - Content Quality: %.1f / 5\n"+
				" - Course Difficulty: %.1f / 5\n"+
				" - Practical Value: %.1f / 5\n"+
				" - Course Organization: %.1f / 5\n"+
				" - Value for Money: %.1f / 5\n"+
				" - Course Comment: %s\n\n"+
				"Instructor Ratings:\n"+
				" - Teaching Quality: %.1f / 5\n"+
				" - Engagement: %.1f / 5\n"+
				" - Responsiveness: %.1f / 5\n"+
				" - Support: %.1f / 5\n"+
				" - Communication: %.1f / 5\n"+
				" - Instructor Comment: %s",
			rating.ContentQuality,
			rating.CourseDifficulty,
			rating.PracticalValue,
			rating.CourseOrganization,
			rating.ValueForMoney,
			rating.CourseComment,
			rating.InstructorRating.TeachingQuality,
			rating.InstructorRating.Engagement,
			rating.InstructorRating.Responsiveness,
			rating.InstructorRating.Support,
			rating.InstructorRating.Communication,
			rating.InstructorRating.InstructorComment,
		)

		notif := &domain.Notification{
			Title:      "New Rating Alert",
			Channel:    "email",
			EventType:  "course_rating",
			Category:   "message",
			ReceiverID: courseDetails.Instructor.UserID,
			Receiver: domain.MapType{
				"email": courseDetails.Instructor.Email,
			},
			Metadata: domain.MapType{
				"body": map[string]any{
					"Header":  fmt.Sprintf("Your course <strong>%s</strong> has received a new rating", courseDetails.CourseTitle),
					"Message": template.HTML(message),
				},
			},
		}

		if _, err := s.notificationService.CreateNotification(bctx, notif); err != nil {
			log.Println("notification error:", err)
		} else {
			log.Printf("notification created for course %s\n", courseDetails.CourseTitle)
		}
	}(rating, courseWithInstructorDetail)

	return nil

}

func (s *RatingsService) UpdateSessionAndInstructorRating(ctx context.Context, rating *domain.SessionRatingAggregate) error {

	valid, err := s.repo.IsSessionRatingTokenValid(ctx, rating.SessionRating.RatingToken)
	if err != nil {
		return err
	}

	if !valid {
		return domain.ErrExpiredToken
	}

	sessionOverall := (rating.SessionRating.SessionQuality +
		rating.SessionRating.TutorPreparation +
		rating.SessionRating.Communication +
		rating.SessionRating.Helpfulness +
		rating.SessionRating.TimeManagement) / 5

	rating.SessionRating.Overall = sessionOverall

	err = s.repo.UpdateSessionRating(ctx, &rating.SessionRating)

	if err != nil {
		return err
	}
	InstructorId, err := s.repo.GetSessionDetailsByRatingToken(ctx, rating.SessionRating.RatingToken)
	if err != nil {

		return err
	}

	err = s.repo.DeleteSessionRatingToken(ctx, rating.SessionRating.RatingToken)
	if err != nil {

		return err
	}

	validTutor, err := s.repo.IsInstructorRatingTokenValid(ctx, rating.InstructorRating.RatingToken)
	if !validTutor {
		return domain.ErrExpiredToken
	}
	if err != nil {

		return err
	}
	overAllInstructorating := float64(rating.InstructorRating.Communication+rating.InstructorRating.Engagement+rating.InstructorRating.Responsiveness+rating.InstructorRating.Support+rating.InstructorRating.TeachingQuality) / 5
	rating.InstructorRating.Overall = overAllInstructorating

	err = s.repo.UpdateInstructorRating(ctx, &rating.InstructorRating)
	if err != nil {
		return err
	}

	err = s.repo.DeleteInstructorRatingsToken(ctx, rating.InstructorRating.RatingToken)
	if err != nil {

		return err
	}

	email, err := s.UserService.GetEmailFromProfileID(ctx, *InstructorId)
	if err != nil {

		return err
	}

	go func(rating *domain.SessionRatingAggregate, email string) {
		bctx := context.Background()

		message := fmt.Sprintf(
			"Session Rating Details:\n"+
				"- Quality: %.1f / 5\n"+
				"- Tutor Preparation: %.1f / 5\n"+
				"- Communication: %.1f / 5\n"+
				"- Helpfulness: %.1f / 5\n"+
				"- Time Management: %.1f / 5\n"+
				"- Comment: %s\n\n"+
				"Instructor Ratings:\n"+
				" - Teaching Quality: %.1f / 5\n"+
				" - Engagement: %.1f / 5\n"+
				" - Responsiveness: %.1f / 5\n"+
				" - Support: %.1f / 5\n"+
				" - Communication: %.1f / 5\n"+
				" - Instructor Comment: %s",
			rating.SessionRating.SessionQuality,
			rating.SessionRating.TutorPreparation,
			rating.SessionRating.Communication,
			rating.SessionRating.Helpfulness,
			rating.SessionRating.TimeManagement,
			rating.SessionRating.SessionComment,
			rating.InstructorRating.TeachingQuality,
			rating.InstructorRating.Engagement,
			rating.InstructorRating.Responsiveness,
			rating.InstructorRating.Support,
			rating.InstructorRating.Communication,
			rating.InstructorRating.InstructorComment,
		)
		notif := &domain.Notification{
			Title:      "New Rating Alert",
			Channel:    "email",
			EventType:  "session_rating",
			Category:   "message",
			ReceiverID: rating.InstructorRating.InstructorID,
			Receiver: domain.MapType{
				"email": email,
			},
			Metadata: domain.MapType{
				"body": map[string]any{
					"Header":  "You received a new rating",
					"Message": template.HTML(message),
				},
			},
		}

		if _, err := s.notificationService.CreateNotification(bctx, notif); err != nil {
			log.Println("notification error:", err)
		}

	}(rating, email)

	return nil
}

func (s *RatingsService) UpdateCourseRating(ctx context.Context, rating *domain.CourseRatings) error {

	r, ok, err := s.repo.GetCourseRatingByTokenIfValid(ctx, rating.RatingToken)
	if !ok {
		return domain.ErrExpiredToken
	}
	if err != nil {
		return err
	}
	rating.CourseID = r.CourseID
	rating.UserID = r.UserID

	overAllrating := float64(rating.ContentQuality+rating.CourseDifficulty+rating.CourseOrganization+rating.PracticalValue+rating.ValueForMoney) / 5
	rating.Overall = overAllrating
	err = s.repo.UpdateCourseRating(ctx, rating)
	if err != nil {
		return err
	}
	err = s.repo.DeleteCourseRatingToken(ctx, rating.RatingToken)
	if err != nil {
		return err
	}
	return nil

}
func (s *RatingsService) GetCourseRatingByTokenIfValid(ctx context.Context, token uuid.UUID) (*domain.CourseRatings, bool, error) {

	return s.repo.GetCourseRatingByTokenIfValid(ctx, token)
}
func (s *RatingsService) GetCourseIDFromCourseRatingToken(ctx context.Context, token uuid.UUID) (uuid.UUID, error) {
	return s.repo.GetCourseIDFromCourseRatingToken(ctx, token)
}
func (s *RatingsService) UpdateInstructorRating(ctx context.Context, rating *domain.InstructorRating) error {

	valid, err := s.repo.IsInstructorRatingTokenValid(ctx, rating.RatingToken)
	if !valid {
		return domain.ErrExpiredToken
	}
	if err != nil {
		return err
	}
	overAllrating := float64(rating.Communication+rating.Engagement+rating.Responsiveness+rating.Support+rating.TeachingQuality) / 5
	rating.Overall = overAllrating

	err = s.repo.UpdateInstructorRating(ctx, rating)
	if err != nil {
		return err
	}

	err = s.repo.DeleteInstructorRatingsToken(ctx, rating.RatingToken)
	if err != nil {
		return err
	}
	return nil

}
func (s *RatingsService) GetInstructorRating(ctx context.Context) ([]*domain.AvgInstructorRating, error) {
	return s.repo.GetInstructorRating(ctx)
}
func (s *RatingsService) GetCourseInfoFromCourseRatingToken(ctx context.Context, token uuid.UUID) (*domain.CourseInfo, error) {
	return s.repo.GetCourseInfoFromCourseRatingToken(ctx, token)
}
func (s *RatingsService) GetSessionDetailsFromRatingToken(ctx context.Context, ratingToken uuid.UUID) (*domain.SessionRatingDetails, error) {
	return s.repo.GetSessionDetailsFromRatingToken(ctx, ratingToken)
}
