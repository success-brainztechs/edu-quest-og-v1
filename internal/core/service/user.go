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
		return nil, fmt.Errorf("failed to insert user: %w", err)
	}

	// Insert profile
	user, err = s.repo.CreateProfile(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to insert profile: %w", err)
	}
	return user, nil

}

func (s *UserService) GetProfile(ctx context.Context, userPayload *domain.TokenPayload) (map[string]interface{}, error) {
	// Ensure user payload is not nil
	if userPayload == nil {
		return nil, errors.New("invalid authorization payload")
	}

	// Fetch profile from the repository
	profile, err := s.repo.GetUserByID(ctx, userPayload.Userid)
	if err != nil {
		return nil, errors.New("failed to fetch user profile")
	}

	// Prepare and return the profile data as a map
	result := map[string]interface{}{
		"firstname": profile.FirstName,
		"lastname":  profile.LastName,
		"email":     profile.Email,
		"phone":     "9866419059",
	}

	return result, nil
}
