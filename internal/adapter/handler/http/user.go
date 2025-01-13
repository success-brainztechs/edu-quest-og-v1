// handler/user_handler.go
package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"main.go/internal/core/domain"
	"main.go/internal/core/service"
)

type UserHandler struct {
	Service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{Service: service}
}

func (h *UserHandler) RegisterUser(ctx *gin.Context) {
	var req service.RegisterRequest

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Call the service layer
	result, err := h.Service.RegisterUser(ctx.Request.Context(), req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Respond with the result
	ctx.JSON(201, result)
}

func (h *UserHandler) GetProfile(ctx *gin.Context) {
	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization payload"})
		return
	}

	result, err := h.Service.GetProfile(ctx.Request.Context(), userPayload)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, result)
}
