package http

import (
	"time"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
)

type userResponse struct {
	UserID     uuid.UUID `json:"user_id"`
	ProfileID  uuid.UUID `json:"profile_id"`
	FirstName  string    `json:"first_name"`
	MiddleName string    `json:"middle_name"`
	LastName   string    `json:"last_name"`
	Email      string    `json:"email"`
	RoleID     uuid.UUID `json:"role_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func newUserResponse(user *domain.UserAggregate) userResponse {
	return userResponse{
		UserID:     user.User.ID,
		ProfileID:  user.Profile.ID,
		FirstName:  user.Profile.FirstName,
		MiddleName: user.Profile.MiddleName,
		LastName:   user.Profile.LastName,
		Email:      user.User.UserName,
		CreatedAt:  user.User.CreatedAt,
	}
}
