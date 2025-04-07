// handler/user_handler.go
package http

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	svc port.UserService
}

func NewUserHandler(service port.UserService) *UserHandler {
	return &UserHandler{
		svc: service,
	}
}

type RegisterRequest struct {
	FirstName  string `json:"firstname" binding:"required,alpha"`
	LastName   string `json:"lastname" binding:"required,alpha"`
	MiddleName string `json:"middlename"`
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=8"`
	RoleType   string `json:"roletype" binding:"required,oneof=ROLE_STUDENT ROLE_ADMIN ROLE_INSTRUCTOR"`
}

func (h *UserHandler) RegisterUser(ctx *gin.Context) {
	var req RegisterRequest

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": errors})
			return
		}

		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := domain.User{
		UserName: strings.ToLower(req.Email),
		Password: req.Password,
	}
	userAggregate := domain.UserAggregate{
		User:     user,
		RoleType: req.RoleType,
		Profile: &domain.Profile{
			FirstName:  req.FirstName,
			MiddleName: req.MiddleName,
			LastName:   req.LastName,
			Email:      req.Email,
		},
	}

	// Call the service layer
	_, err := h.svc.Register(ctx, &userAggregate)
	if err != nil {
		if err == domain.ErrConflictingData {
			ctx.JSON(http.StatusConflict, gin.H{"error": "Email already in use. Please use a different email."})
			return

		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	rsp := newUserResponse(&userAggregate)

	// Respond with the result
	ctx.JSON(201, rsp)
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

	profile, role_type, err := h.svc.GetProfile(ctx.Request.Context(), userPayload)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rsp := getDetailsResponse(profile, role_type)

	ctx.JSON(http.StatusOK, rsp)
}

type updateUserRequest struct {
	FirstName   string `json:"firstname" binding:"min=2"`
	MiddleName  string `json:"middlename"`
	LastName    string `json:"lastname" binding:"min=2"`
	Phonenumber string `json:"phone" binding:"len=10,numeric"`
	Bio         string `json:"bio"`
}

func (h *UserHandler) UpdateProfile(ctx *gin.Context) {
	var req updateUserRequest

	err := ctx.ShouldBindJSON(&req)

	if err != nil {

		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": errors})
			return
		}

		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	whitespace := strings.Contains(req.FirstName, " ") || strings.Contains(req.LastName, " ") || strings.Contains(req.MiddleName, " ")
	if whitespace {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "name and password cannot contain space"})
		return
	}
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

	p1 := domain.Profile{
		FirstName:   req.FirstName,
		MiddleName:  req.MiddleName,
		LastName:    req.LastName,
		PhoneNumber: req.Phonenumber,
		Bio:         req.Bio,
		User_ID:     userPayload.UserId,
	}

	p2, e2 := h.svc.UpdateProfile(ctx, &p1)
	if e2 != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("error in updating: %v", e2)})
		return
	}

	rsp := getDetailsResponse(p2, "")

	ctx.JSON(http.StatusOK, rsp)

}

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassWord string `json:"new_password" binding:"required,min=8"`
}

func (h *UserHandler) UpdatePassword(ctx *gin.Context) {
	var req UpdatePasswordRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		errors := ValidationErrorResponse(err)

		if len(errors) > 0 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": errors})
			return
		}

		ctx.JSON(http.StatusBadRequest, gin.H{"error": errors})
		return
	}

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
	userID, err := uuid.Parse(userPayload.UserId.String())

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	err = h.svc.UpdatePassword(ctx, req.OldPassword, req.NewPassWord, userID)
	if err != nil {

		if err == domain.ErrConflictingData {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Old password cannot be new password"})
			return
		}
		if err == domain.ErrDataNotFound {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "old password is incorrect"})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return

	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Password changed successfully "})

}
