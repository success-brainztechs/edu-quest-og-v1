package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
)

//go:generate mockgen -source=role.go -destination=mock/role.go -package=mock
type RoleRepository interface {
	Role(ctx context.Context, role *domain.Role) (*domain.Role, error)
}

type RoleService interface {
	CreateRole(ctx context.Context, role *domain.Role) (*domain.Role, error)
}
