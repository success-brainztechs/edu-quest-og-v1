package service_test

// import (
// 	"context"
// 	"errors"
// 	"testing"

// 	"github.com/brianvoe/gofakeit"
// 	"github.com/golang/mock/gomock" // Use consistent gomock package
// 	"main.go/internal/core/domain"
// 	"main.go/internal/core/port/mock"
// 	"main.go/internal/core/service"
// 	"main.go/internal/core/util"
// )

// type loginTestedInput struct {
// 	email    string
// 	password string
// }

// type loginExpectedOutput struct {
// 	token string
// 	err   error
// }

// func TestAuthService_Login(t *testing.T) {
// 	ctx := context.Background()
// 	email := gofakeit.Email()
// 	password := gofakeit.Password(true, true, true, true, false, 8)
// 	hashedPassword, _ := util.HashPassword(password)

// 	user := &domain.User{
// 		UserName: email,
// 		Password: hashedPassword,
// 	}
// 	failUser := &domain.User{
// 		UserName: email,
// 		Password: "wrong password",
// 	}
// 	token := gofakeit.UUID()

// 	testCases := []struct {
// 		desc  string
// 		mocks func(
// 			userRepo *mock.MockUserRepository,
// 			tokenService *mock.MockTokenService,
// 		)
// 		input    loginTestedInput
// 		expected loginExpectedOutput
// 	}{
// 		{
// 			desc: "Success",
// 			mocks: func(
// 				userRepo *mock.MockUserRepository,
// 				tokenService *mock.MockTokenService,
// 			) {
// 				userRepo.EXPECT().
// 					GetUserByEmail(gomock.Any(), gomock.Eq(email)).
// 					Times(1).
// 					Return(user, nil)
// 				tokenService.EXPECT().
// 					CreateToken(gomock.Eq(user)).
// 					Times(1).
// 					Return(token, nil)
// 			},
// 			input: loginTestedInput{
// 				email:    email,
// 				password: password,
// 			},
// 			expected: loginExpectedOutput{
// 				token: token,
// 				err:   nil,
// 			},
// 		},
// 		{
// 			desc: "Invalid Password",
// 			mocks: func(
// 				userRepo *mock.MockUserRepository,
// 				tokenService *mock.MockTokenService,
// 			) {
// 				userRepo.EXPECT().
// 					GetUserByEmail(gomock.Any(), gomock.Eq(email)).
// 					Times(1).
// 					Return(failUser, nil)
// 			},
// 			input: loginTestedInput{
// 				email:    email,
// 				password: password,
// 			},
// 			expected: loginExpectedOutput{
// 				token: "",
// 				err:   errors.New("invalid credentials"),
// 			},
// 		},
// 		{
// 			desc: "User Not Found",
// 			mocks: func(
// 				userRepo *mock.MockUserRepository,
// 				tokenService *mock.MockTokenService,
// 			) {
// 				userRepo.EXPECT().
// 					GetUserByEmail(gomock.Any(), gomock.Eq(email)).
// 					Times(1).
// 					Return(nil, errors.New("user not found"))
// 			},
// 			input: loginTestedInput{
// 				email:    email,
// 				password: password,
// 			},
// 			expected: loginExpectedOutput{
// 				token: "",
// 				err:   errors.New("user not found"),
// 			},
// 		},
// 	}

// 	for _, tc := range testCases {
// 		t.Run(tc.desc, func(t *testing.T) {
// 			t.Parallel()
// 			ctrl := gomock.NewController(t) // Use consistent gomock controller
// 			defer ctrl.Finish()

// 			userRepo := mock.NewMockUserRepository(ctrl)
// 			tokenService := mock.NewMockTokenService(ctrl)

// 			tc.mocks(userRepo, tokenService)

// 			authService := service.NewAuthService(userRepo, tokenService)

// 			token, err := authService.Login(ctx, tc.input.email, tc.input.password)
// 			if (err != nil && tc.expected.err != nil && err.Error() != tc.expected.err.Error()) || (err == nil && tc.expected.err != nil) || (err != nil && tc.expected.err == nil) {
// 				t.Errorf("[case: %s] expected to get error %q; got %q", tc.desc, tc.expected.err, err)
// 			}
// 			if token != tc.expected.token {
// 				t.Errorf("[case: %s] expected to get token %q; got %q", tc.desc, tc.expected.token, token)
// 			}
// 		})
// 	}
// }
