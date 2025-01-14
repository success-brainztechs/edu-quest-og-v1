package port

import (
	"context"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
)

//go:generate mockgen -source=user.go -destination=mock/user.go -package=mock

type UserRepository interface {
	//GetUserByUserName selects user by username
	GetUserByUserName(ctx context.Context, email string) (*domain.User, error)

	//GetUserById selects user by ID
	GetUserByID(ctx context.Context, id uuid.UUID) (*domain.Profile, error)

	//GetRoleIDByRoleType gets the RoleID according to the RoleType
	GetRoleIDByRoleType(ctx context.Context, roleType string) (uuid.UUID, error)

	//Inserts the profile into the database
	CreateUser(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error)
	CreateProfile(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error)
}

type UserService interface {

	// Register registers a new user
	Register(ctx context.Context, user *domain.UserAggregate) (*domain.UserAggregate, error)
	GetProfile(ctx context.Context, userPayload *domain.TokenPayload) (map[string]interface{}, error)
	// GetUser returns a user by id
	// GetUser(ctx context.Context, id uint64) (*domain.User, error)
	// // ListUsers returns a list of users with pagination
	// ListUsers(ctx context.Context, skip, limit uint64) ([]domain.User, error)
	// // UpdateUser updates a user
	// UpdateUser(ctx context.Context, user *domain.User) (*domain.User, error)
	// // DeleteUser deletes a user
	// DeleteUser(ctx context.Context, id uint64) error
}
