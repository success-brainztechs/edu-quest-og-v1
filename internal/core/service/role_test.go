package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port/mock"
	"github.com/brainztechs/edu-quest/internal/core/service"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type roleTestInput struct {
	role *domain.Role
}

type roleExpectedOutput struct {
	role *domain.Role
	err  error
}

func TestRoleService_Role(t *testing.T) {
	ctx := context.Background()
	Name := "ROLE_ADMIN"

	userInput := &domain.Role{
		RoleType: Name,
	}
	userOutput := &domain.Role{
		ID:       uuid.New(),
		RoleType: Name,
	}

	testCases := []struct {
		desc  string
		mocks func(
			roleRepository *mock.MockRoleRepository,
		)
		input    roleTestInput
		expected roleExpectedOutput
	}{{
		desc: "Success",
		mocks: func(roleRepository *mock.MockRoleRepository) {
			roleRepository.EXPECT().Role(ctx, userInput).Return(userOutput, nil)

		},
		input: roleTestInput{
			role: userInput,
		},
		expected: roleExpectedOutput{
			role: userOutput,
			err:  nil,
		},
	},
		{
			desc: "Failure",
			mocks: func(roleRepository *mock.MockRoleRepository) {
				//roleRepository.EXPECT().Role(ctx, userInput).Return(nil, errors.New("role type incorrect"))
			},
			input: roleTestInput{
				role: userInput,
			},
			expected: roleExpectedOutput{
				role: nil,
				err:  errors.New("role type incorrect"),
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			roleRepo := mock.NewMockRoleRepository(ctrl)
			tc.mocks(roleRepo)

			roleService := service.NewRoleService(roleRepo)

			role, err := roleService.CreateRole(ctx, tc.input.role)
			assert.Equal(t, tc.expected.err, err, "Error Mismatch")
			assert.Equal(t, tc.expected.role, role, "Role mismatch")
		})
	}
}
