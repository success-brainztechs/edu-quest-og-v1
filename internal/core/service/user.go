package service

import (
	"context"
	"errors"
	"fmt"

	"time"

	"github.com/google/uuid"

	"main.go/internal/core/domain"
	"main.go/internal/core/port"
	"main.go/internal/core/util"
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
		return nil, errors.New("error creating User")
	}

	// Insert profile
	user, err = s.repo.CreateProfile(ctx, user)
	if err != nil {
		return nil, errors.New("error Creating Profile")
	}
	return user, nil

}

func (s *UserService) GetProfile(ctx context.Context, userPayload *domain.TokenPayload) (*domain.Profile, error) {
	// Ensure user payload is not nil
	if userPayload == nil {
		return nil, errors.New("invalid authorization payload")
	}
	// Fetch profile from the repository
	profile, err := s.repo.GetProfileByUserID(ctx, userPayload.UserId)
	if err != nil {
		return nil, err
	}

	return profile, nil

}

func (s *UserService) UpdatePassword(ctx context.Context, oldpass string, newPass string, us uuid.UUID) error {

	user, err := s.repo.GetUserById(ctx, us)
	if err != nil {

		return err
	}
	err = util.CheckPasswordHash(oldpass, user.Password)

	if err != nil {

		return errors.New("you got this")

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

	existingProfile, err := s.repo.GetProfileByUserID(ctx, profile.User_ID)
	if err != nil {
		if errors.Is(err, domain.ErrDataNotFound) {
			return nil, err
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

func (s *UserService) GetInstructorNameOfPublishedCourse(ctx context.Context) ([]string, error) {
	return s.repo.GetInstructorNameOfPublishedCourse(ctx)

}
