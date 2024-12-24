// handler/user_handler.go
package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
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
	ctx.JSON(http.StatusCreated, result)
}
