package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"main.go/internal/adapter/storage/postgres/repository"
	"main.go/internal/core/domain" // Assume domain defines valid roles
)

type RoleService struct {
	Repo *repository.RoleRepository
}

func NewRoleService(repo *repository.RoleRepository) *RoleService {
	return &RoleService{Repo: repo}
}

func (s *RoleService) CreateRole(ctx context.Context, roleReq string) (uuid.UUID, error) {
	// Validate the role type
	if err := s.ValidateRole(roleReq); err != nil {
		return uuid.Nil, err
	}

	// Generate a new role ID and timestamps
	roleID := uuid.New()
	now := time.Now()

	// Delegate to repository
	err := s.Repo.CreateRole(ctx, roleID, roleReq, now, now)
	return roleID, err
}

func (s *RoleService) ValidateRole(roleName string) error {
	validRoles := map[string]bool{
		string(domain.ROLE_ADMIN):      true,
		string(domain.ROLE_INSTRUCTOR): true,
		string(domain.ROLE_STUDENT):    true,
	}

	if !validRoles[roleName] {
		return fmt.Errorf("invalid role type: %s", roleName)
	}

	return nil
}
