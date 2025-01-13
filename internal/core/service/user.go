package service

import (
	"context"
	"errors"
	"fmt"

	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"main.go/internal/adapter/storage/postgres/repository"

	"main.go/internal/core/domain"
	"main.go/internal/core/util"
)

type UserService struct {
	Repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{Repo: repo}
}

type RegisterRequest struct {
	FirstName  string `json:"firstname" binding:"required"`
	LastName   string `json:"lastname" binding:"required"`
	MiddleName string `json:"middlename"`
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=8"`
	RoleType   string `json:"roletype"`
}

func (s *UserService) RegisterUser(ctx context.Context, req RegisterRequest) (map[string]interface{}, error) {
	// Generate IDs and timestamps
	userID := uuid.New()
	profileID := uuid.New()
	now := time.Now()
	password, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("error hasing password:%w", err)
	}

	// Fetch role ID
	roleID, err := s.Repo.GetRoleIDByRoleType(ctx, req.RoleType)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch role ID: %w", err)
	}

	// Start a transaction directly on the pool
	tx, err := s.Repo.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback(ctx)
			panic(p)
		} else if err != nil {
			tx.Rollback(ctx)
		} else {
			tx.Commit(ctx)
		}
	}()

	// Insert user
	err = s.Repo.InsertUser(ctx, tx, userID, req.Email, password, roleID, now, now)
	if err != nil {
		return nil, fmt.Errorf("failed to insert user: %w", err)
	}

	// Insert profile
	err = s.Repo.InsertProfile(ctx, tx, profileID, req.FirstName, req.MiddleName, req.LastName, req.Email, userID, now, now)
	if err != nil {
		return nil, fmt.Errorf("failed to insert profile: %w", err)
	}

	// Return the response
	return map[string]interface{}{
		"user_id":     userID,
		"profile_id":  profileID,
		"first_name":  req.FirstName,
		"middle_name": req.MiddleName,
		"last_name":   req.LastName,
		"email":       req.Email,
		"role_id":     roleID,
		"created_at":  now,
	}, nil
}

func (s *UserService) GetProfile(ctx context.Context, userPayload *domain.TokenPayload) (map[string]interface{}, error) {
	// Ensure user payload is not nil
	if userPayload == nil {
		return nil, errors.New("invalid authorization payload")
	}

	// Fetch profile from the repository
	profile, err := s.Repo.GetUserByID(ctx, userPayload.Userid)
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
