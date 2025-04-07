package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
)

/* pattern for role service is take a reference of the repository*/
type RoleService struct {
	Repo port.RoleRepository //role service takes a roleRepository as the reference
}

func NewRoleService(repo port.RoleRepository) *RoleService { //cosntructor call which take a repository as a
	return &RoleService{Repo: repo} // parameter and return a service in this case  role service
}

func (s *RoleService) CreateRole(ctx context.Context, role *domain.Role) (*domain.Role, error) { //a service which creates role and validate the role type
	// Validate the role type
	if err := isValidRole(role.RoleType); err != true {
		return nil, errors.New("role type incorrect")
	}

	// Generate a new role ID and timestamps

	role.ID = uuid.New()
	role.CreatedAt = time.Now()
	role.UpdatedAt = time.Now()

	_, err := s.Repo.Role(ctx, role)
	return role, err
}

func isValidRole(roleName string) bool {
	if roleName == "ROLE_ADMIN" || roleName == "ROLE_INSTRUCTOR" || roleName == "ROLE_STUDENT" {
		return true
	}
	return false
}
