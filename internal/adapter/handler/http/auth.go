package http

import (
	"net/http"
	"strings"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	Service       port.AuthService
	loginTracking port.LoginTrackingService
}

func NewAuthHandler(svc port.AuthService, loginService port.LoginTrackingService) *AuthHandler {
	return &AuthHandler{
		svc,
		loginService,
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

		handleError(ctx, err)
		return
	}

	email := strings.ToLower(req.Email)

	login := domain.Login{
		Email:    email,
		Password: req.Password,
	}

	meta := extractMeta(ctx)

	tracking := domain.LoginTracking{
		IPAddress: meta.IPAddress,
		UserAgent: meta.UserAgent,
		Method:    "password",
	}

	token, err := ah.Service.Login(ctx, &login, &tracking)
	if err != nil {
		handleError(ctx, err)
		return
	}
	loginSuccess(ctx, token)
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) Refresh(ctx *gin.Context) {
	var req RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	data, err := h.Service.Refresh(ctx, req.RefreshToken)
	if err != nil {
		handleError(ctx, err)
		return
	}
	resp := loginResponse(data)
	handleSuccess(ctx, resp)

}

func (h *AuthHandler) Logout(ctx *gin.Context) {

	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrUnauthorized)
		return
	}
	err := h.Service.DeleteRefreshTokenBySessionID(ctx, userPayload.SessionID)
	if err != nil {
		handleError(ctx, err)

	}
	handleSuccess(ctx, nil)
}
