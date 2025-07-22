package http

import (
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/google/uuid"
)

type userResponse struct {
	UserID     uuid.UUID `json:"user_id"`
	ProfileID  uuid.UUID `json:"profile_id"`
	FirstName  string    `json:"first_name"`
	MiddleName string    `json:"middle_name"`
	LastName   string    `json:"last_name"`
	Email      string    `json:"email"`
	CreatedAt  time.Time `json:"created_at"`
	Token      string    `json:"Token"`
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
		Token:      user.Token,
	}
}

type profileResponse struct {
	FirstName  string    `json:"firstname"`
	MiddleName string    `json:"middlename"`
	LastName   string    `json:"lastname"`
	Phone      string    `json:"phone"`
	Bio        string    `json:"bio"`
	Email      string    `json:"email"`
	Roletype   string    `json:"role_type"`
	Id         uuid.UUID `json:"user_id"`
}

func getDetailsResponse(profile *domain.Profile, roletype string) profileResponse {
	return profileResponse{
		FirstName:  profile.FirstName,
		MiddleName: profile.MiddleName,
		LastName:   profile.LastName,
		Phone:      profile.PhoneNumber,
		Bio:        profile.Bio,
		Email:      profile.Email,
		Roletype:   roletype,
		Id:         profile.User_ID,
	}
}
