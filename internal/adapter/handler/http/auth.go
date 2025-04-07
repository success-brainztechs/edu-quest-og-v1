package http

import (
	"net/http"
	"strings"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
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
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": errors})
			return
		}

		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	email := strings.ToLower(req.Email)

	token, err := ah.Service.Login(ctx, email, req.Password)
	if err != nil {
		if err == domain.ErrDataNotFound {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid email or password"})
			return
		}
		ctx.JSON(500, gin.H{"error:": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{ //if everything is ok we respond this for the request
		"token": token,
	})
}
