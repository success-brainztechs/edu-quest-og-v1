package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"main.go/internal/core/port"
)

type AuthHandler struct {
	Service port.AuthService
}

func NewAuthHandler(svc port.AuthService) *AuthHandler {
	return &AuthHandler{
		svc,
	}
}

type loginrequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

func (ah *AuthHandler) Login(ctx *gin.Context) {
	var request loginrequest

	if err := ctx.ShouldBindBodyWithJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := ah.Service.Login(ctx, request.Email, request.Password)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error:": err.Error()})
	}

	ctx.JSON(http.StatusOK, gin.H{ //if everything is ok we respond this for the request
		"token": token,
	})
}
