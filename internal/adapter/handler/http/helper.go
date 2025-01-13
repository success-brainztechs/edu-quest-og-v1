package http

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"main.go/internal/core/domain"
)

func ValidateRole(roleName string) error {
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

func getAuthPayload(ctx *gin.Context, key string) *domain.TokenPayload {
	return ctx.MustGet(key).(*domain.TokenPayload)
}
