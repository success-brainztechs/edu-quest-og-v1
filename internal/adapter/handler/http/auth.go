package http

import (
	"net/http"
	"strings"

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
	var req loginrequest

	if err := ctx.ShouldBindBodyWithJSON(&req); err != nil {

		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	email := strings.ToLower(req.Email)

	token, err := ah.Service.Login(ctx, email, req.Password)
	if err != nil {
		ctx.JSON(500, gin.H{"error:": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{ //if everything is ok we respond this for the request
		"token": token,
	})
}
