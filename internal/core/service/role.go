package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"main.go/internal/adapter/storage/postgres/repository"
	"main.go/internal/core/domain"
)

/* pattern for role service is take a reference of the repository*/
type RoleService struct {
	Repo *repository.RoleRepository //role service takes a roleRepository as the reference
}

func NewRoleService(repo *repository.RoleRepository) *RoleService { //cosntructor call which take a repository as a
	return &RoleService{Repo: repo} // parameter and return a service in this case  role service
}

func (s *RoleService) CreateRole(ctx context.Context, roleReq string) (uuid.UUID, error) { //a service which creates role and validate the role type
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
