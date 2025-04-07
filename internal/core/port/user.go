package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

//go:generate mockgen -source=user.go -destination=mock/user.go -package=mock

type UserRepository interface {
	//GetUserByUserName selects user by username
	GetUserByUserName(ctx context.Context, email string) (*domain.User, error)

	//GetUserById selects user by ID
	GetProfileByUserID(ctx context.Context, id uuid.UUID) (*domain.Profile, string, error)

	//GetRoleIDByRoleType gets the RoleID according to the RoleType
	GetRoleIDByRoleType(ctx context.Context, roleType string) (uuid.UUID, error)

	//Inserts the profile into the database
	CreateUser(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error)

	//Creates profile after user is created
	CreateProfile(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error)

	Update(ctx context.Context, profile *domain.Profile) (*domain.Profile, error)

	UpdatePassword(ctx context.Context, Newpass string, courseID uuid.UUID) error

	GetUserById(ctx context.Context, userId uuid.UUID) (*domain.User, error)
	//GetInstructorNameOfPublishedCourse(ctx context.Context) ([]string, error)
}

type UserService interface {

	// Register registers a new user
	Register(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error)
	//Gets the Profile of requested user
	GetProfile(ctx context.Context, userPayload *domain.TokenPayload) (*domain.Profile, string, error)
	//Updates the profile
	UpdateProfile(ctx context.Context, profile *domain.Profile) (*domain.Profile, error)

	UpdatePassword(ctx context.Context, oldpass string, newPass string, us uuid.UUID) error

	//GetInstructorNameOfPublishedCourse(ctx context.Context) ([]string, error)
}
