package users_service

import (
	"errors"
	"testing"

	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
)

func TestLoginUserInputValidate(t *testing.T) {
	testCases := []struct {
		name    string
		input   LoginUserInput
		wantErr error
	}{
		{
			name: "valid input",
			input: LoginUserInput{
				Login:    "test@example.com",
				Password: "Password123",
			},
			wantErr: nil,
		},
		{
			name: "empty login",
			input: LoginUserInput{
				Login:    "",
				Password: "Password123",
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "empty password",
			input: LoginUserInput{
				Login:    "test@example.com",
				Password: "",
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:    "empty input",
			input:   LoginUserInput{},
			wantErr: core_errors.ErrInvalidArgument,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestCreateUserInputValidate(t *testing.T) {
	validInput := CreateUserInput{
		Role:     "buyer",
		Email:    "test@example.com",
		Password: "Password123",
		Name:     "Alex",
	}

	testCases := []struct {
		name    string
		modify  func(*CreateUserInput)
		wantErr error
	}{
		{
			name: "valid buyer",
		},
		{
			name: "valid seller",
			modify: func(i *CreateUserInput) {
				i.Role = "seller"
			},
		},
		{
			name: "invalid role",
			modify: func(i *CreateUserInput) {
				i.Role = "admin"
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "empty role",
			modify: func(i *CreateUserInput) {
				i.Role = ""
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "invalid email",
			modify: func(i *CreateUserInput) {
				i.Email = "invalid-email"
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "empty email",
			modify: func(i *CreateUserInput) {
				i.Email = ""
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "short password",
			modify: func(i *CreateUserInput) {
				i.Password = "123"
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "empty password",
			modify: func(i *CreateUserInput) {
				i.Password = ""
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "short name",
			modify: func(i *CreateUserInput) {
				i.Name = "Al"
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "empty name",
			modify: func(i *CreateUserInput) {
				i.Name = ""
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "valid phone",
			modify: func(i *CreateUserInput) {
				phone := "+79990001234"
				i.PhoneNumber = &phone
			},
		},
		{
			name: "invalid phone",
			modify: func(i *CreateUserInput) {
				phone := "abc123"
				i.PhoneNumber = &phone
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			input := validInput

			if tc.modify != nil {
				tc.modify(&input)
			}

			err := input.Validate()

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestChangePasswordInputValidate(t *testing.T) {
	testCases := []struct {
		name    string
		input   ChangePasswordInput
		wantErr error
	}{
		{
			name: "valid input",
			input: ChangePasswordInput{
				OldPassword: "Password123",
				NewPassword: "Password456",
			},
		},
		{
			name: "empty old password",
			input: ChangePasswordInput{
				NewPassword: "Password456",
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "empty new password",
			input: ChangePasswordInput{
				OldPassword: "Password123",
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "short new password",
			input: ChangePasswordInput{
				OldPassword: "Password123",
				NewPassword: "123",
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:    "empty input",
			input:   ChangePasswordInput{},
			wantErr: core_errors.ErrInvalidArgument,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestPatchUserInputValidate(t *testing.T) {
	strPtr := func(value string) *string {
		return &value
	}

	testCases := []struct {
		name    string
		input   PatchUserInput
		wantErr error
	}{
		{
			name: "valid name",
			input: PatchUserInput{
				Password:  "Password123",
				Name:      strPtr("Alex"),
				NameIsSet: true,
			},
		},
		{
			name: "valid email",
			input: PatchUserInput{
				Password:   "Password123",
				Email:      strPtr("new@example.com"),
				EmailIsSet: true,
			},
		},
		{
			name: "valid phone",
			input: PatchUserInput{
				Password:         "Password123",
				PhoneNumber:      strPtr("+79990001234"),
				PhoneNumberIsSet: true,
			},
		},
		{
			name: "remove phone",
			input: PatchUserInput{
				Password:         "Password123",
				PhoneNumber:      nil,
				PhoneNumberIsSet: true,
			},
		},
		{
			name: "update multiple fields",
			input: PatchUserInput{
				Password:         "Password123",
				Name:             strPtr("Alex"),
				NameIsSet:        true,
				Email:            strPtr("new@example.com"),
				EmailIsSet:       true,
				PhoneNumber:      nil,
				PhoneNumberIsSet: true,
			},
		},
		{
			name: "empty password",
			input: PatchUserInput{
				Name:      strPtr("Alex"),
				NameIsSet: true,
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "no fields to update",
			input: PatchUserInput{
				Password: "Password123",
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "null name",
			input: PatchUserInput{
				Password:  "Password123",
				Name:      nil,
				NameIsSet: true,
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "empty name",
			input: PatchUserInput{
				Password:  "Password123",
				Name:      strPtr(""),
				NameIsSet: true,
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "short name",
			input: PatchUserInput{
				Password:  "Password123",
				Name:      strPtr("Al"),
				NameIsSet: true,
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "null email",
			input: PatchUserInput{
				Password:   "Password123",
				Email:      nil,
				EmailIsSet: true,
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "empty email",
			input: PatchUserInput{
				Password:   "Password123",
				Email:      strPtr(""),
				EmailIsSet: true,
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "invalid email",
			input: PatchUserInput{
				Password:   "Password123",
				Email:      strPtr("invalid-email"),
				EmailIsSet: true,
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "invalid phone",
			input: PatchUserInput{
				Password:         "Password123",
				PhoneNumber:      strPtr("abc123"),
				PhoneNumberIsSet: true,
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name: "empty phone",
			input: PatchUserInput{
				Password:         "Password123",
				PhoneNumber:      strPtr(""),
				PhoneNumberIsSet: true,
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestDeleteUserInputValidate(t *testing.T) {
	testCases := []struct {
		name    string
		input   DeleteUserInput
		wantErr error
	}{
		{
			name: "valid password",
			input: DeleteUserInput{
				Password: "Password123",
			},
		},
		{
			name: "empty password",
			input: DeleteUserInput{
				Password: "",
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.input.Validate()

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}
