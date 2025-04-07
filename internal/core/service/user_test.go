package service_test

// import (
// 	"context"
// 	"errors"
// 	"testing"
// 	"time"

// 	"github.com/brianvoe/gofakeit/v7"
// 	"github.com/golang/mock/gomock"
// 	"github.com/google/uuid"
// 	"github.com/stretchr/testify/assert"
// 	"github.com/brainztechs/edu-quest/internal/core/domain"
// 	"github.com/brainztechs/edu-quest/internal/core/port/mock"
// 	"github.com/brainztechs/edu-quest/internal/core/service"
// 	"github.com/brainztechs/edu-quest/internal/core/util"
// )

// type registrerTestedInput struct {
// 	user *domain.UserAggregate
// }

// type registerExpectedOutcome struct {
// 	user *domain.UserAggregate
// 	err  error
// }

// func TestUserService_Register(t *testing.T) {
// 	ctx := context.Background()
// 	firstName := gofakeit.Name()
// 	middleName := gofakeit.Name()
// 	lastName := gofakeit.Name()
// 	email := gofakeit.Email()
// 	userpassword := gofakeit.Password(true, true, true, true, false, 8)
// 	hashedPassword, _ := util.HashPassword(userpassword)

// 	userInput := &domain.UserAggregate{
// 		User: domain.User{
// 			UserName: email,
// 			Password: hashedPassword,
// 		},
// 		RoleType: "Role_Admin",
// 		Profile: &domain.Profile{
// 			FirstName:  firstName,
// 			MiddleName: middleName,
// 			LastName:   lastName,
// 		},
// 	}

// 	userOutput := &domain.UserAggregate{
// 		User: domain.User{
// 			ID:     uuid.New(),
// 			RoleId: uuid.MustParse("2b902db6-091e-484d-8c95-00b3bd38d698"),
// 		},
// 		RoleType: "Role_Admin",
// 		Profile: &domain.Profile{
// 			ID:         uuid.New(),
// 			FirstName:  firstName,
// 			MiddleName: middleName,
// 			LastName:   lastName,
// 			Email:      email,
// 			CreatedAt:  time.Now(),
// 		},
// 	}

// 	testCases := []struct {
// 		desc  string
// 		mocks func(
// 			userRepo *mock.MockUserRepository,
// 		)
// 		input    registrerTestedInput
// 		expected registerExpectedOutcome
// 	}{
// 		{
// 			desc: "Success",
// 			mocks: func(userRepo *mock.MockUserRepository) {
// 				userRepo.EXPECT().GetRoleIDByRoleType(ctx, "Role_Admin").Return(uuid.MustParse("2b902db6-091e-484d-8c95-00b3bd38d698"), nil)
// 				userRepo.EXPECT().CreateUser(gomock.Any(), gomock.Eq(userInput)).Return(userOutput, nil)
// 				userRepo.EXPECT().CreateProfile(ctx, gomock.Any()).Return(userOutput, nil)

// 			},
// 			input: registrerTestedInput{
// 				user: userInput,
// 			},
// 			expected: registerExpectedOutcome{
// 				user: userOutput,
// 				err:  nil,
// 			},
// 		},
// 		{
// 			desc: "Fail_Creation",
// 			mocks: func(userRepo *mock.MockUserRepository) {
// 				userRepo.EXPECT().GetRoleIDByRoleType(ctx, "Role_Admin").Return(uuid.MustParse("2b902db6-091e-484d-8c95-00b3bd38d698"), nil)
// 				userRepo.EXPECT().CreateUser(ctx, gomock.Any()).Return(nil, errors.New("error creating User"))

// 			},
// 			input: registrerTestedInput{
// 				user: userInput,
// 			},
// 			expected: registerExpectedOutcome{
// 				user: nil,
// 				err:  errors.New("error creating User"),
// 			},
// 		},
// 	}

// 	for _, tc := range testCases {
// 		t.Run(tc.desc, func(t *testing.T) {

// 			ctrl := gomock.NewController(t)
// 			defer ctrl.Finish()

// 			userRepo := mock.NewMockUserRepository(ctrl)
// 			tc.mocks(userRepo)

// 			userService := service.NewUserService(userRepo)

// 			user, err := userService.Register(ctx, tc.input.user)
// 			assert.Equal(t, tc.expected.err, err, "Error Mismatch")
// 			assert.Equal(t, tc.expected.user, user, "User Mismatch")

// 		})
// 	}
// }
