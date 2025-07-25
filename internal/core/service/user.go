package service

import (
	"context"
	"errors"
	"fmt"

	"time"

	"github.com/google/uuid"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/brainztechs/edu-quest/internal/core/util"
)

type UserService struct {
	repo port.UserRepository
}

func NewUserService(repo port.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error) {
	// Generate IDs and timestamps
	user.User.ID = uuid.New()

	now := time.Now()

	user.User.CreatedAt = now
	user.User.UpdatedAt = now

	user.Profile.ID = uuid.New()

	password, err := util.HashPassword(user.User.Password)
	if err != nil {
		return nil, fmt.Errorf("error hasing password:%w", err)
	}
	user.User.Password = password

	// Fetch role ID
	roleID, err := s.repo.GetRoleIDByRoleType(ctx, user.RoleType)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch role ID: %w", err)
	}

	user.User.RoleId = roleID

	// Insert user
	user, err = s.repo.CreateUser(ctx, user)

	if err != nil {
		return nil, err
	}

	// Insert profile
	user, err = s.repo.CreateProfile(ctx, user)
	if err != nil {
		return nil, err
	}
	return user, nil

}

func (s *UserService) GetProfile(ctx context.Context, userPayload *domain.TokenPayload) (*domain.Profile, string, error) {
	// Ensure user payload is not nil
	if userPayload == nil {
		return nil, "", errors.New("invalid authorization payload")
	}
	// Fetch profile from the repository
	profile, role, err := s.repo.GetProfileByUserID(ctx, userPayload.UserId)
	if err != nil {
		return nil, "", err
	}

	return profile, role, nil

}

func (s *UserService) InsertInstructorBio(ctx context.Context, instructor *domain.InstructorBioAggregate, user_id uuid.UUID) (*domain.InstructorBioAggregate, error) {

	//First get the profile id.
	profile_id, err := s.repo.GetProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}
	// call

	_, err = s.repo.CompleteBasicProfile(ctx, instructor, profile_id)
	if err != nil {
		return nil, errors.New("could not complete basic profile of instructor")
	}

	_, err = s.repo.CreateInstructorProfile(ctx, instructor, profile_id)
	if err != nil {
		return nil, errors.New("could not create instructor profile")
	}

	for _, languageId := range instructor.Languages {
		parsedLanguageId, err := uuid.Parse(languageId)
		if err != nil {
			return nil, errors.New("could not parse language id")
		}
		exists := s.repo.CheckIfLanguageExists(ctx, parsedLanguageId)
		if !exists {
			return nil, errors.New("language doesn't exist")
		}

		err = s.repo.InsertInstructorLangauge(ctx, instructor.Id, parsedLanguageId)
		if err != nil {
			return nil, err
		}
	}

	for _, categoryId := range instructor.Categories {
		parsedCategoryId, err := uuid.Parse(categoryId)
		if err != nil {
			return nil, errors.New("could not parse course category id")
		}
		exists := s.repo.CheckIfCategoryExists(ctx, parsedCategoryId)
		if !exists {
			return nil, errors.New("course category doesn't exist")
		}

		err = s.repo.InsertInstructorCourseCategory(ctx, instructor.Id, parsedCategoryId)
		if err != nil {
			return nil, errors.New("could not insert instructor course category")
		}
	}

	return instructor, nil

}

func (s *UserService) InsertInstructorCertifications(ctx context.Context, certifications []domain.Certificate, user_id uuid.UUID) ([]domain.Certificate, error) {
	//First get the instructor_profile id.
	profile_id, err := s.repo.GetInstructorProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	for i := range certifications {
		_, err := s.repo.InsertInstructorCertification(ctx, &certifications[i], *profile_id)

		if err != nil {
			return nil, fmt.Errorf("failed to insert certification: %w", err)
		}
	}

	return certifications, nil
}

func (s *UserService) InsertInstructorEducations(ctx context.Context, educations []domain.Education, user_id uuid.UUID) ([]domain.Education, error) {
	//First get the instructor_profile id.
	profile_id, err := s.repo.GetInstructorProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	for i := range educations {
		_, err := s.repo.InsertInstructorEducation(ctx, &educations[i], *profile_id)

		if err != nil {
			return nil, fmt.Errorf("failed to insert education: %w", err)
		}
	}

	return educations, nil
}

func (s *UserService) InsertInstructorPricing(ctx context.Context, pricing *domain.Pricing, user_id uuid.UUID) (*domain.Pricing, error) {
	//First get the instructor_profile id.
	profile_id, err := s.repo.GetInstructorProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	_, err = s.repo.InsertInstructorPricing(ctx, pricing, *profile_id)

	if err != nil {
		return nil, fmt.Errorf("failed to insert pricing: %w", err)
	}

	return pricing, nil
}

func (s *UserService) InsertInstructorVideoUrl(ctx context.Context, video_url string, user_id uuid.UUID) (*string, error) {
	profile_id, err := s.repo.GetProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	_, err = s.repo.InsertInstructorVideoUrl(ctx, video_url, *profile_id)

	if err != nil {
		return nil, fmt.Errorf("failed to insert video url: %w", err)
	}

	return &video_url, nil
}

func (s *UserService) InsertInstructorAvailability(ctx context.Context, availability *domain.InstructorAvailability, user_id uuid.UUID) (*domain.InstructorAvailability, error) {
	profile_id, err := s.repo.GetInstructorProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	_, err = s.repo.InsertInstructorAvailability(ctx, availability, *profile_id)

	if err != nil {
		return nil, fmt.Errorf("failed to insert availabilty data: %w", err)
	}

	return availability, nil
}

func (s *UserService) UpdatePassword(ctx context.Context, oldpass string, newPass string, us uuid.UUID) error {

	user, err := s.repo.GetUserById(ctx, us)
	if err != nil {

		return err
	}
	if oldpass == newPass {
		return domain.ErrSamePassword

	}

	err = util.CheckPasswordHash(oldpass, user.Password)

	if err != nil {

		return domain.ErrDataNotFound

	}

	newPassHased, err := util.HashPassword(newPass)

	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	err = s.repo.UpdatePassword(ctx, newPassHased, user.ID)

	if err != nil {
		return err
	}

	return nil

}

func (s *UserService) UpdateProfile(ctx context.Context, profile *domain.Profile) (*domain.Profile, error) {

	existingProfile, _, err := s.repo.GetProfileByUserID(ctx, profile.User_ID)
	if err != nil {
		if errors.Is(err, domain.ErrDataNotFound) {
			return nil, domain.ErrDataNotFound
		}
		return nil, err
	}

	// Check if there's any actual data to update
	emptyData := profile.FirstName == "" &&
		profile.MiddleName == "" &&
		profile.LastName == "" &&
		profile.PhoneNumber == "" &&
		profile.Bio == ""

	if emptyData {
		return nil, err
	}

	sameData := profile.FirstName == existingProfile.FirstName &&
		profile.MiddleName == existingProfile.MiddleName &&
		profile.LastName == existingProfile.LastName &&
		profile.Email == existingProfile.Email &&
		profile.PhoneNumber == existingProfile.PhoneNumber &&
		profile.Bio == existingProfile.Bio

	if sameData {
		return nil, nil
	}

	profile.ID = existingProfile.ID

	// Update the user's profile in the database
	updatedProfile, err := s.repo.Update(ctx, profile)
	if err != nil {
		return nil, err
	}

	return updatedProfile, nil
}
