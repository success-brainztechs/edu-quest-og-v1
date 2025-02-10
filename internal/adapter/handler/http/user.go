// handler/user_handler.go
package http

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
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
	FirstName  string `json:"firstname" binding:"required"`
	LastName   string `json:"lastname" binding:"required"`
	MiddleName string `json:"middlename"`
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=8"`
	RoleType   string `json:"roletype"`
}

func (h *UserHandler) RegisterUser(ctx *gin.Context) {
	var req RegisterRequest

	// Bind and validate the request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := domain.User{
		UserName: req.Email,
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
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	rsp := newUserResponse(&userAggregate)

	// Respond with the result
	ctx.JSON(200, rsp)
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

	profile, err := h.svc.GetProfile(ctx.Request.Context(), userPayload)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rsp := getDetailsResponse(profile)

	ctx.JSON(http.StatusOK, rsp)
}

type updateUserRequest struct {
	FirstName   string `json:"firstname"`
	MiddleName  string `json:"middlename"`
	LastName    string `json:"lastname"`
	Phonenumber string `json:"phone"`
	Bio         string `json:"bio"`
}

func (h *UserHandler) UpdateProfile(ctx *gin.Context) {
	var req updateUserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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

	rsp := getDetailsResponse(p2)

	ctx.JSON(http.StatusOK, rsp)

}

type UpdatePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassWord string `json:"new_password"`
}

func (h *UserHandler) UpdatePassword(ctx *gin.Context) {
	var req UpdatePasswordRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {

		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err})
		return

	}

	ctx.JSON(http.StatusOK, gin.H{"message": "Password changed successfully "})

}

func (h *UserHandler) GetInstructorNames(ctx *gin.Context) {

	instructor, err := h.svc.GetInstructorNameOfPublishedCourse(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, instructor)

}
