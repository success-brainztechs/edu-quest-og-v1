package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"main.go/internal/core/service"
)

type RoleHandler struct {
	Service *service.RoleService
}

func NewRoleHandler(service *service.RoleService) *RoleHandler {
	return &RoleHandler{Service: service}
}

type GetRoleRequest struct {
	Name string `json:"name" binding:"required"` // JSON field should be lowercase for consistency
}

func (h *RoleHandler) Role(ctx *gin.Context) {
	var req GetRoleRequest

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call the service layer
	roleID, err := h.Service.CreateRole(ctx.Request.Context(), req.Name)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Respond to the client
	ctx.JSON(http.StatusOK, gin.H{
		"role_id":   roleID,
		"role_name": req.Name,
	})
}
