package users_service

import (
	"context"
	"errors"
	"reflect"
	"testing"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

func TestPatchUser(t *testing.T) {
	password := "Password123"

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password), bcrypt.MinCost,
	)
	if err != nil {
		t.Fatal(err)
	}

	activeUser := core_domain.User{
		ID:           1,
		Status:       "active",
		Name:         "Old Name",
		Email:        "old@example.com",
		PasswordHash: string(hash),
	}

	deletedUser := activeUser
	deletedUser.Status = "deleted"

	newName := "New Name"
	newEmail := "new@example.com"
	newPhone := "+79991234567"

	validInput := PatchUserInput{
		Password:  password,
		Name:      &newName,
		NameIsSet: true,
	}

	wrongPasswordInput := validInput
	wrongPasswordInput.Password = "WrongPassword123"

	emailInput := PatchUserInput{
		Password:   password,
		Email:      &newEmail,
		EmailIsSet: true,
	}

	phoneInput := PatchUserInput{
		Password:         password,
		PhoneNumber:      &newPhone,
		PhoneNumberIsSet: true,
	}

	clearPhoneInput := PatchUserInput{
		Password:         password,
		PhoneNumber:      nil,
		PhoneNumberIsSet: true,
	}

	multipleFieldsInput := PatchUserInput{
		Password:         password,
		Name:             &newName,
		NameIsSet:        true,
		Email:            &newEmail,
		EmailIsSet:       true,
		PhoneNumber:      &newPhone,
		PhoneNumberIsSet: true,
	}

	repoErr := errors.New("database error")

	testCases := []struct {
		name           string
		input          PatchUserInput
		repoUser       core_domain.User
		getErr         error
		patchErr       error
		wantErr        error
		wantGetCalls   int
		wantPatchCalls int
	}{
		{
			name:    "invalid input",
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:         "user not found",
			input:        validInput,
			getErr:       core_errors.ErrNotFound,
			wantErr:      core_errors.ErrUnauthorized,
			wantGetCalls: 1,
		},
		{
			name:         "repository lookup error",
			input:        validInput,
			getErr:       repoErr,
			wantErr:      repoErr,
			wantGetCalls: 1,
		},
		{
			name:         "deleted user",
			input:        validInput,
			repoUser:     deletedUser,
			wantErr:      core_errors.ErrUnauthorized,
			wantGetCalls: 1,
		},
		{
			name:         "wrong password",
			input:        wrongPasswordInput,
			repoUser:     activeUser,
			wantErr:      core_errors.ErrUnauthorized,
			wantGetCalls: 1,
		},
		{
			name:           "repository patch error",
			input:          validInput,
			repoUser:       activeUser,
			patchErr:       repoErr,
			wantErr:        repoErr,
			wantGetCalls:   1,
			wantPatchCalls: 1,
		},
		{
			name:           "patch conflict",
			input:          emailInput,
			repoUser:       activeUser,
			patchErr:       core_errors.ErrConflict,
			wantErr:        core_errors.ErrConflict,
			wantGetCalls:   1,
			wantPatchCalls: 1,
		},
		{
			name:           "update name",
			input:          validInput,
			repoUser:       activeUser,
			wantGetCalls:   1,
			wantPatchCalls: 1,
		},
		{
			name:           "update email",
			input:          emailInput,
			repoUser:       activeUser,
			wantGetCalls:   1,
			wantPatchCalls: 1,
		},
		{
			name:           "update phone",
			input:          phoneInput,
			repoUser:       activeUser,
			wantGetCalls:   1,
			wantPatchCalls: 1,
		},
		{
			name:           "clear phone",
			input:          clearPhoneInput,
			repoUser:       activeUser,
			wantGetCalls:   1,
			wantPatchCalls: 1,
		},
		{
			name:           "update multiple fields",
			input:          multipleFieldsInput,
			repoUser:       activeUser,
			wantGetCalls:   1,
			wantPatchCalls: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			getCalls := 0
			patchCalls := 0

			var expectedUser core_domain.User

			expectedPatch := core_domain.UserPatch{
				Email:            tc.input.Email,
				EmailIsSet:       tc.input.EmailIsSet,
				Name:             tc.input.Name,
				NameIsSet:        tc.input.NameIsSet,
				PhoneNumber:      tc.input.PhoneNumber,
				PhoneNumberIsSet: tc.input.PhoneNumberIsSet,
			}

			repo := &MockUsersRepository{
				GetUserByUserIDFunc: func(
					ctx context.Context,
					userID int64,
				) (core_domain.User, error) {
					getCalls++

					if userID != 1 {
						t.Errorf("unexpected user ID: %d", userID)
					}

					return tc.repoUser, tc.getErr
				},

				PatchUserFunc: func(
					ctx context.Context,
					userID int64,
					passwordHash string,
					patch core_domain.UserPatch,
				) (core_domain.User, error) {
					patchCalls++

					if userID != 1 {
						t.Errorf("unexpected user ID: %d", userID)
					}

					if passwordHash != tc.repoUser.PasswordHash {
						t.Error("unexpected password hash")
					}

					if !reflect.DeepEqual(patch, expectedPatch) {
						t.Errorf("unexpected patch: %+v", patch)
					}

					if tc.patchErr != nil {
						return core_domain.User{}, tc.patchErr
					}

					expectedUser = tc.repoUser

					if tc.input.NameIsSet && tc.input.Name != nil {
						expectedUser.Name = *tc.input.Name
					}

					if tc.input.EmailIsSet && tc.input.Email != nil {
						expectedUser.Email = *tc.input.Email
					}

					if tc.input.PhoneNumberIsSet {
						expectedUser.PhoneNumber = tc.input.PhoneNumber
					}

					return expectedUser, nil
				},
			}

			service := NewUsersService(repo, nil)

			user, err := service.PatchUser(
				context.Background(),
				1,
				tc.input,
			)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("expected error %v, got %v", tc.wantErr, err)
			}

			if !reflect.DeepEqual(user, expectedUser) {
				t.Error("returned user does not match expected user")
			}

			if getCalls != tc.wantGetCalls {
				t.Errorf("expected %d get calls, got %d",
					tc.wantGetCalls, getCalls)
			}

			if patchCalls != tc.wantPatchCalls {
				t.Errorf("expected %d patch calls, got %d",
					tc.wantPatchCalls, patchCalls)
			}
		})
	}
}
